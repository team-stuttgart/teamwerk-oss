//! Browser-Hülle um Signals libsignal-protocol: PQXDH, Triple Ratchet und
//! Sender Keys. Hier steht keine eigene Kryptografie, nur die Übersetzung
//! zwischen JavaScript und den Aufrufen der Bibliothek.

mod store;

use std::time::{Duration, SystemTime};

use futures_util::FutureExt;
use js_sys::{Array, Uint8Array};
use libsignal_protocol::*;
use rand::rngs::OsRng;
use rand::{Rng, TryRngCore};
use store::{Store, session_name};
use uuid::Uuid;
use wasm_bindgen::prelude::*;

type Res<T> = Result<T, JsError>;

fn fail(e: impl std::fmt::Display) -> JsError {
    JsError::new(&e.to_string())
}

/// Der Speicher liegt im Arbeitsspeicher, die async-Aufrufe sind sofort fertig.
fn now<T, E: std::fmt::Display>(f: impl Future<Output = Result<T, E>>) -> Res<T> {
    f.now_or_never().ok_or_else(|| JsError::new("store not ready"))?.map_err(fail)
}

/// Jedes Gerät hat eine eigene Adresse; die Gerätenummer von Signal bleibt 1.
fn address(name: &str) -> Res<ProtocolAddress> {
    Ok(ProtocolAddress::new(name.to_owned(), DeviceId::new(1).map_err(fail)?))
}

fn time(ms: f64) -> SystemTime {
    SystemTime::UNIX_EPOCH + Duration::from_millis(ms as u64)
}

fn uuid(s: &str) -> Res<Uuid> {
    Uuid::parse_str(s).map_err(fail)
}

/// Öffentlicher Teil eines Vorschlüssels.
#[wasm_bindgen(getter_with_clone)]
pub struct PublicPreKey {
    pub id: u32,
    pub key: Vec<u8>,
    /// Leer bei Einmal-Schlüsseln.
    pub signature: Vec<u8>,
}

/// Was der Absender vom Server über ein fremdes Gerät bekommt.
#[wasm_bindgen]
pub struct Bundle {
    registration: u32,
    identity: Vec<u8>,
    signed: (u32, Vec<u8>, Vec<u8>),
    kyber: (u32, Vec<u8>, Vec<u8>),
    one_time: Option<(u32, Vec<u8>)>,
}

#[wasm_bindgen]
impl Bundle {
    #[wasm_bindgen(constructor)]
    pub fn new(registration: u32, identity: Vec<u8>) -> Bundle {
        Bundle { registration, identity, signed: Default::default(), kyber: Default::default(), one_time: None }
    }
    pub fn signed(&mut self, id: u32, key: Vec<u8>, signature: Vec<u8>) {
        self.signed = (id, key, signature);
    }
    pub fn kyber(&mut self, id: u32, key: Vec<u8>, signature: Vec<u8>) {
        self.kyber = (id, key, signature);
    }
    #[wasm_bindgen(js_name = oneTime)]
    pub fn one_time(&mut self, id: u32, key: Vec<u8>) {
        self.one_time = Some((id, key));
    }
}

/// Verschlüsselte Nachricht für genau ein Gerät. `kind`: 2 = laufende Sitzung,
/// 3 = Nachricht, die zugleich die Sitzung aufbaut.
#[wasm_bindgen(getter_with_clone)]
pub struct Sealed {
    pub kind: u8,
    pub body: Vec<u8>,
}

/// Ein Gerät mit all seinen Schlüsseln und Sitzungen.
#[wasm_bindgen]
pub struct Device {
    store: Store,
}

#[wasm_bindgen]
impl Device {
    /// Neues Gerät mit frischer Identität.
    pub fn create() -> Device {
        let mut rng = OsRng.unwrap_err();
        let store = Store::default();
        store.put("identity".into(), IdentityKeyPair::generate(&mut rng).serialize().to_vec());
        store.put("registration".into(), rng.random_range(1u32..16380).to_be_bytes().to_vec());
        Device { store }
    }

    /// Stellt ein Gerät aus gesicherten Zeilen `[Name, Uint8Array]` wieder her.
    pub fn load(rows: Array) -> Res<Device> {
        let store = Store::default();
        for row in rows.iter() {
            let row: Array = row.dyn_into().map_err(|_| JsError::new("row expected"))?;
            let name = row.get(0).as_string().ok_or_else(|| JsError::new("name expected"))?;
            store.load(name, Uint8Array::new(&row.get(1)).to_vec());
        }
        let device = Device { store };
        now(device.store.get_identity_key_pair())?;
        Ok(device)
    }

    /// Seit dem letzten Aufruf geänderte Zeilen `[Name, Uint8Array | null]`.
    #[wasm_bindgen(js_name = takeChanges)]
    pub fn take_changes(&self) -> Array {
        self.store.take_changes().into_iter().map(|(name, value)| {
            let v = value.map_or(JsValue::NULL, |b| Uint8Array::from(b.as_slice()).into());
            Array::of2(&name.into(), &v)
        }).collect()
    }

    #[wasm_bindgen(js_name = identityKey)]
    pub fn identity_key(&self) -> Res<Vec<u8>> {
        Ok(now(self.store.get_identity_key_pair())?.identity_key().serialize().to_vec())
    }
    #[wasm_bindgen(js_name = registrationId)]
    pub fn registration_id(&self) -> Res<u32> {
        now(self.store.get_local_registration_id())
    }

    /// Einmal-Schlüssel erzeugen; hochgeladen wird nur der öffentliche Teil.
    #[wasm_bindgen(js_name = createPreKeys)]
    pub fn create_pre_keys(&mut self, start: u32, count: u32) -> Res<Vec<PublicPreKey>> {
        let mut rng = OsRng.unwrap_err();
        (start..start + count).map(|id| {
            let pair = KeyPair::generate(&mut rng);
            now(self.store.save_pre_key(id.into(), &PreKeyRecord::new(id.into(), &pair)))?;
            Ok(PublicPreKey { id, key: pair.public_key.serialize().to_vec(), signature: vec![] })
        }).collect()
    }

    #[wasm_bindgen(js_name = createSignedPreKey)]
    pub fn create_signed_pre_key(&mut self, id: u32, now_ms: f64) -> Res<PublicPreKey> {
        let mut rng = OsRng.unwrap_err();
        let pair = KeyPair::generate(&mut rng);
        let key = pair.public_key.serialize().to_vec();
        let identity = now(self.store.get_identity_key_pair())?;
        let signature = identity.private_key().calculate_signature(&key, &mut rng).map_err(fail)?.to_vec();
        let record = SignedPreKeyRecord::new(id.into(), Timestamp::from_epoch_millis(now_ms as u64), &pair, &signature);
        now(self.store.save_signed_pre_key(id.into(), &record))?;
        Ok(PublicPreKey { id, key, signature })
    }

    #[wasm_bindgen(js_name = createKyberPreKey)]
    pub fn create_kyber_pre_key(&mut self, id: u32, now_ms: f64) -> Res<PublicPreKey> {
        let mut rng = OsRng.unwrap_err();
        let pair = kem::KeyPair::generate(kem::KeyType::Kyber1024, &mut rng);
        let key = pair.public_key.serialize().to_vec();
        let identity = now(self.store.get_identity_key_pair())?;
        let signature = identity.private_key().calculate_signature(&key, &mut rng).map_err(fail)?.to_vec();
        let record = KyberPreKeyRecord::new(id.into(), Timestamp::from_epoch_millis(now_ms as u64), &pair, &signature);
        now(self.store.save_kyber_pre_key(id.into(), &record))?;
        Ok(PublicPreKey { id, key, signature })
    }

    /// Löscht signierte und Post-Quantum-Vorschlüssel mit kleinerer Nummer.
    #[wasm_bindgen(js_name = dropPreKeysBefore)]
    pub fn drop_pre_keys_before(&mut self, id: u32) {
        for prefix in ["sp:", "k:", "ku:"] {
            for name in self.store.names(prefix) {
                let n = name[prefix.len()..].split(':').next().and_then(|s| s.parse::<u32>().ok());
                if n.is_some_and(|n| n < id) {
                    self.store.remove(&name);
                }
            }
        }
    }

    /// Bekannter Identitätsschlüssel eines anderen Geräts.
    #[wasm_bindgen(js_name = knownIdentity)]
    pub fn known_identity(&self, peer: &str) -> Res<Option<Vec<u8>>> {
        Ok(now(self.store.get_identity(&address(peer)?))?.map(|k| k.serialize().to_vec()))
    }

    #[wasm_bindgen(js_name = hasSession)]
    pub fn has_session(&self, peer: &str, now_ms: f64) -> Res<bool> {
        match now(self.store.load_session(&address(peer)?))? {
            Some(s) => s.has_usable_sender_chain(time(now_ms), SessionUsabilityRequirements::all()).map_err(fail),
            None => Ok(false),
        }
    }

    /// Verwirft die Sitzung: Die nächste Nachricht baut eine neue auf.
    #[wasm_bindgen(js_name = dropSession)]
    pub fn drop_session(&mut self, peer: &str) -> Res<()> {
        self.store.remove(&session_name(&address(peer)?));
        Ok(())
    }

    /// Sitzung zu einem fremden Gerät aufbauen (PQXDH).
    #[wasm_bindgen(js_name = startSession)]
    pub fn start_session(&mut self, me: &str, peer: &str, b: &Bundle, now_ms: f64) -> Res<()> {
        let one_time = b.one_time.as_ref()
            .map(|(id, k)| PublicKey::deserialize(k).map(|k| (PreKeyId::from(*id), k)))
            .transpose().map_err(fail)?;
        let bundle = PreKeyBundle::new(
            b.registration,
            DeviceId::new(1).map_err(fail)?,
            one_time,
            b.signed.0.into(),
            PublicKey::deserialize(&b.signed.1).map_err(fail)?,
            b.signed.2.clone(),
            b.kyber.0.into(),
            kem::PublicKey::deserialize(&b.kyber.1).map_err(fail)?,
            b.kyber.2.clone(),
            IdentityKey::decode(&b.identity).map_err(fail)?,
        ).map_err(fail)?;
        now(process_prekey_bundle(
            &address(peer)?, &address(me)?, &mut self.store.clone(), &mut self.store.clone(),
            &bundle, time(now_ms), &mut OsRng.unwrap_err(),
        ))
    }

    pub fn encrypt(&mut self, me: &str, peer: &str, plain: &[u8], now_ms: f64) -> Res<Sealed> {
        let c = now(message_encrypt(
            plain, &address(peer)?, &address(me)?, &mut self.store.clone(), &mut self.store.clone(),
            time(now_ms), &mut OsRng.unwrap_err(),
        ))?;
        Ok(Sealed { kind: c.message_type() as u8, body: c.serialize().to_vec() })
    }

    pub fn decrypt(&mut self, me: &str, peer: &str, kind: u8, body: &[u8]) -> Res<Vec<u8>> {
        let c = match kind {
            2 => CiphertextMessage::SignalMessage(SignalMessage::try_from(body).map_err(fail)?),
            3 => CiphertextMessage::PreKeySignalMessage(PreKeySignalMessage::try_from(body).map_err(fail)?),
            _ => return Err(JsError::new("unknown message kind")),
        };
        now(message_decrypt(
            &c, &address(peer)?, &address(me)?, &mut self.store.clone(), &mut self.store.clone(),
            &mut self.store.clone(), &self.store.clone(), &mut self.store.clone(), &mut OsRng.unwrap_err(),
        ))
    }

    /// Eigener Gruppenschlüssel, den die anderen Geräte einzeln verschlüsselt
    /// bekommen. Er beginnt beim aktuellen Stand, nicht bei früheren Nachrichten.
    #[wasm_bindgen(js_name = groupKey)]
    pub fn group_key(&mut self, me: &str, distribution: &str) -> Res<Vec<u8>> {
        Ok(now(create_sender_key_distribution_message(
            &address(me)?, uuid(distribution)?, &mut self.store.clone(), &mut OsRng.unwrap_err(),
        ))?.serialized().to_vec())
    }
    /// Nimmt den Gruppenschlüssel eines anderen Geräts an und liefert seine Kennung.
    #[wasm_bindgen(js_name = acceptGroupKey)]
    pub fn accept_group_key(&mut self, peer: &str, message: &[u8]) -> Res<String> {
        let m = SenderKeyDistributionMessage::try_from(message).map_err(fail)?;
        now(process_sender_key_distribution_message(&address(peer)?, &m, &mut self.store.clone()))?;
        Ok(m.distribution_id().map_err(fail)?.to_string())
    }
    #[wasm_bindgen(js_name = dropGroupKey)]
    pub fn drop_group_key(&mut self, me: &str, distribution: &str) {
        self.store.remove(&format!("g:{me}:{distribution}"));
    }
    #[wasm_bindgen(js_name = groupEncrypt)]
    pub fn group_encrypt(&mut self, me: &str, distribution: &str, plain: &[u8]) -> Res<Vec<u8>> {
        Ok(now(group_encrypt(
            &mut self.store.clone(), &address(me)?, uuid(distribution)?, plain, &mut OsRng.unwrap_err(),
        ))?.serialized().to_vec())
    }
    #[wasm_bindgen(js_name = groupDecrypt)]
    pub fn group_decrypt(&mut self, peer: &str, body: &[u8]) -> Res<Vec<u8>> {
        now(group_decrypt(body, &mut self.store.clone(), &address(peer)?))
    }
}
