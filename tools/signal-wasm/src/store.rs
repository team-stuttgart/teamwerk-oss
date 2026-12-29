//! Speicher für libsignal: eine flache Tabelle Name → Bytes. Jede Änderung wird
//! vermerkt, damit die Web-App sie in IndexedDB sichern kann, bevor sie eine
//! Nachricht verschickt oder anzeigt.
//!
//! Namen: `identity`, `registration`, `i:<Adresse>` fremde Identitäten,
//! `s:<Adresse>` Sitzungen, `p:<id>` Einmal-Schlüssel, `sp:<id>` signierte und
//! `k:<id>` Post-Quantum-Vorschlüssel, `ku:…` deren Wiederverwendungsschutz,
//! `g:<Adresse>:<uuid>` Gruppenschlüssel.

use std::cell::RefCell;
use std::collections::{BTreeMap, BTreeSet};
use std::rc::Rc;

use async_trait::async_trait;
use libsignal_protocol::*;
use uuid::Uuid;

type Result<T> = std::result::Result<T, SignalProtocolError>;

#[derive(Default)]
struct Table {
    rows: BTreeMap<String, Vec<u8>>,
    dirty: BTreeSet<String>,
}

/// Klone teilen sich dieselbe Tabelle: libsignal verlangt je Aufgabe einen
/// eigenen veränderlichen Zugriff.
#[derive(Clone, Default)]
pub struct Store(Rc<RefCell<Table>>);

impl Store {
    pub fn load(&self, name: String, value: Vec<u8>) {
        self.0.borrow_mut().rows.insert(name, value);
    }
    pub fn get(&self, name: &str) -> Option<Vec<u8>> {
        self.0.borrow().rows.get(name).cloned()
    }
    pub fn put(&self, name: String, value: Vec<u8>) {
        let mut t = self.0.borrow_mut();
        t.dirty.insert(name.clone());
        t.rows.insert(name, value);
    }
    pub fn remove(&self, name: &str) {
        let mut t = self.0.borrow_mut();
        if t.rows.remove(name).is_some() {
            t.dirty.insert(name.to_owned());
        }
    }
    pub fn names(&self, prefix: &str) -> Vec<String> {
        let t = self.0.borrow();
        t.rows.range(prefix.to_owned()..).map(|(k, _)| k).take_while(|k| k.starts_with(prefix)).cloned().collect()
    }
    /// Seit dem letzten Aufruf geänderte Zeilen; `None` = gelöscht.
    pub fn take_changes(&self) -> Vec<(String, Option<Vec<u8>>)> {
        let mut t = self.0.borrow_mut();
        let dirty = std::mem::take(&mut t.dirty);
        dirty.into_iter().map(|k| { let v = t.rows.get(&k).cloned(); (k, v) }).collect()
    }
}

pub fn session_name(a: &ProtocolAddress) -> String {
    format!("s:{}", a.name())
}
fn identity_name(a: &ProtocolAddress) -> String {
    format!("i:{}", a.name())
}
fn sender_key_name(a: &ProtocolAddress, id: Uuid) -> String {
    format!("g:{}:{id}", a.name())
}

#[async_trait(?Send)]
impl IdentityKeyStore for Store {
    async fn get_identity_key_pair(&self) -> Result<IdentityKeyPair> {
        let raw = self.get("identity").ok_or_else(|| SignalProtocolError::InvalidArgument("no identity".into()))?;
        IdentityKeyPair::try_from(raw.as_slice())
    }
    async fn get_local_registration_id(&self) -> Result<u32> {
        let raw = self.get("registration").and_then(|b| b.try_into().ok())
            .ok_or_else(|| SignalProtocolError::InvalidArgument("no registration id".into()))?;
        Ok(u32::from_be_bytes(raw))
    }
    async fn save_identity(&mut self, address: &ProtocolAddress, identity: &IdentityKey) -> Result<IdentityChange> {
        let new = identity.serialize().to_vec();
        let old = self.get(&identity_name(address));
        if old.as_ref() == Some(&new) {
            return Ok(IdentityChange::NewOrUnchanged);
        }
        // is_trusted_identity hat einen Wechsel vorher schon abgelehnt.
        self.put(identity_name(address), new);
        Ok(IdentityChange::from_changed(old.is_some()))
    }
    /// Eine Adresse ist genau ein Gerät und bekommt nie einen neuen Schlüssel:
    /// Wer neu einrichtet, ist ein neues Gerät. Ein anderer Schlüssel unter
    /// bekannter Adresse ist deshalb immer untergeschoben.
    async fn is_trusted_identity(&self, address: &ProtocolAddress, identity: &IdentityKey, _: Direction) -> Result<bool> {
        Ok(self.get(&identity_name(address)).is_none_or(|k| k[..] == identity.serialize()[..]))
    }
    async fn get_identity(&self, address: &ProtocolAddress) -> Result<Option<IdentityKey>> {
        self.get(&identity_name(address)).map(|k| IdentityKey::decode(&k)).transpose()
    }
}

#[async_trait(?Send)]
impl PreKeyStore for Store {
    async fn get_pre_key(&self, id: PreKeyId) -> Result<PreKeyRecord> {
        PreKeyRecord::deserialize(&self.get(&format!("p:{id}")).ok_or(SignalProtocolError::InvalidPreKeyId)?)
    }
    async fn save_pre_key(&mut self, id: PreKeyId, record: &PreKeyRecord) -> Result<()> {
        self.put(format!("p:{id}"), record.serialize()?);
        Ok(())
    }
    async fn remove_pre_key(&mut self, id: PreKeyId) -> Result<()> {
        self.remove(&format!("p:{id}"));
        Ok(())
    }
}

#[async_trait(?Send)]
impl SignedPreKeyStore for Store {
    async fn get_signed_pre_key(&self, id: SignedPreKeyId) -> Result<SignedPreKeyRecord> {
        SignedPreKeyRecord::deserialize(&self.get(&format!("sp:{id}")).ok_or(SignalProtocolError::InvalidSignedPreKeyId)?)
    }
    async fn save_signed_pre_key(&mut self, id: SignedPreKeyId, record: &SignedPreKeyRecord) -> Result<()> {
        self.put(format!("sp:{id}"), record.serialize()?);
        Ok(())
    }
}

#[async_trait(?Send)]
impl KyberPreKeyStore for Store {
    async fn get_kyber_pre_key(&self, id: KyberPreKeyId) -> Result<KyberPreKeyRecord> {
        KyberPreKeyRecord::deserialize(&self.get(&format!("k:{id}")).ok_or(SignalProtocolError::InvalidKyberPreKeyId)?)
    }
    async fn save_kyber_pre_key(&mut self, id: KyberPreKeyId, record: &KyberPreKeyRecord) -> Result<()> {
        self.put(format!("k:{id}"), record.serialize()?);
        Ok(())
    }
    /// Der Post-Quantum-Vorschlüssel gilt bis zum nächsten Wechsel („last
    /// resort"). Derselbe Verbindungsaufbau darf aber nur einmal gelten.
    async fn mark_kyber_pre_key_used(&mut self, id: KyberPreKeyId, ec: SignedPreKeyId, base_key: &PublicKey) -> Result<()> {
        let hex: String = base_key.serialize().iter().map(|b| format!("{b:02x}")).collect();
        let name = format!("ku:{id}:{ec}:{hex}");
        if self.get(&name).is_some() {
            return Err(SignalProtocolError::InvalidMessage(CiphertextMessageType::PreKey, "reused base key".into()));
        }
        self.put(name, vec![1]);
        Ok(())
    }
}

#[async_trait(?Send)]
impl SessionStore for Store {
    async fn load_session(&self, address: &ProtocolAddress) -> Result<Option<SessionRecord>> {
        self.get(&session_name(address)).map(|b| SessionRecord::deserialize(&b)).transpose()
    }
    async fn store_session(&mut self, address: &ProtocolAddress, record: &SessionRecord) -> Result<()> {
        self.put(session_name(address), record.serialize()?);
        Ok(())
    }
}

#[async_trait(?Send)]
impl SenderKeyStore for Store {
    async fn store_sender_key(&mut self, sender: &ProtocolAddress, id: Uuid, record: &SenderKeyRecord) -> Result<()> {
        self.put(sender_key_name(sender, id), record.serialize()?);
        Ok(())
    }
    async fn load_sender_key(&mut self, sender: &ProtocolAddress, id: Uuid) -> Result<Option<SenderKeyRecord>> {
        self.get(&sender_key_name(sender, id)).map(|b| SenderKeyRecord::deserialize(&b)).transpose()
    }
}
