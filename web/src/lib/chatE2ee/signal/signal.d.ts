/* tslint:disable */
/* eslint-disable */

/**
 * Was der Absender vom Server über ein fremdes Gerät bekommt.
 */
export class Bundle {
    free(): void;
    [Symbol.dispose](): void;
    kyber(id: number, key: Uint8Array | number[], signature: Uint8Array | number[]): void;
    constructor(registration: number, identity: Uint8Array | number[]);
    oneTime(id: number, key: Uint8Array | number[]): void;
    signed(id: number, key: Uint8Array | number[], signature: Uint8Array | number[]): void;
}

/**
 * Ein Gerät mit all seinen Schlüsseln und Sitzungen.
 */
export class Device {
    private constructor();
    free(): void;
    [Symbol.dispose](): void;
    /**
     * Nimmt den Gruppenschlüssel eines anderen Geräts an und liefert seine Kennung.
     */
    acceptGroupKey(peer: string, message: Uint8Array | number[]): string;
    createKyberPreKey(id: number, now_ms: number): PublicPreKey;
    /**
     * Einmal-Schlüssel erzeugen; hochgeladen wird nur der öffentliche Teil.
     */
    createPreKeys(start: number, count: number): PublicPreKey[];
    createSignedPreKey(id: number, now_ms: number): PublicPreKey;
    /**
     * Neues Gerät mit frischer Identität.
     */
    static create(): Device;
    decrypt(me: string, peer: string, kind: number, body: Uint8Array | number[]): Uint8Array;
    dropGroupKey(me: string, distribution: string): void;
    /**
     * Löscht signierte und Post-Quantum-Vorschlüssel mit kleinerer Nummer.
     */
    dropPreKeysBefore(id: number): void;
    /**
     * Verwirft die Sitzung: Die nächste Nachricht baut eine neue auf.
     */
    dropSession(peer: string): void;
    encrypt(me: string, peer: string, plain: Uint8Array | number[], now_ms: number): Sealed;
    groupDecrypt(peer: string, body: Uint8Array | number[]): Uint8Array;
    groupEncrypt(me: string, distribution: string, plain: Uint8Array | number[]): Uint8Array;
    /**
     * Eigener Gruppenschlüssel, den die anderen Geräte einzeln verschlüsselt
     * bekommen. Er beginnt beim aktuellen Stand, nicht bei früheren Nachrichten.
     */
    groupKey(me: string, distribution: string): Uint8Array;
    hasSession(peer: string, now_ms: number): boolean;
    identityKey(): Uint8Array;
    /**
     * Bekannter Identitätsschlüssel eines anderen Geräts.
     */
    knownIdentity(peer: string): Uint8Array | undefined;
    /**
     * Stellt ein Gerät aus gesicherten Zeilen `[Name, Uint8Array]` wieder her.
     */
    static load(rows: Array<any>): Device;
    registrationId(): number;
    /**
     * Sitzung zu einem fremden Gerät aufbauen (PQXDH).
     */
    startSession(me: string, peer: string, b: Bundle, now_ms: number): void;
    /**
     * Seit dem letzten Aufruf geänderte Zeilen `[Name, Uint8Array | null]`.
     */
    takeChanges(): Array<any>;
}

/**
 * Öffentlicher Teil eines Vorschlüssels.
 */
export class PublicPreKey {
    private constructor();
    free(): void;
    [Symbol.dispose](): void;
    id: number;
    get key(): Uint8Array;
    set key(value: Uint8Array | number[]);
    /**
     * Leer bei Einmal-Schlüsseln.
     */
    get signature(): Uint8Array;
    /**
     * Leer bei Einmal-Schlüsseln.
     */
    set signature(value: Uint8Array | number[]);
}

/**
 * Verschlüsselte Nachricht für genau ein Gerät. `kind`: 2 = laufende Sitzung,
 * 3 = Nachricht, die zugleich die Sitzung aufbaut.
 */
export class Sealed {
    private constructor();
    free(): void;
    [Symbol.dispose](): void;
    get body(): Uint8Array;
    set body(value: Uint8Array | number[]);
    kind: number;
}

export type InitInput = RequestInfo | URL | Response | BufferSource | WebAssembly.Module;

export interface InitOutput {
    readonly memory: WebAssembly.Memory;
    readonly __wbg_bundle_free: (a: number, b: number) => void;
    readonly __wbg_device_free: (a: number, b: number) => void;
    readonly __wbg_get_publicprekey_id: (a: number) => number;
    readonly __wbg_get_publicprekey_key: (a: number, b: number) => void;
    readonly __wbg_get_publicprekey_signature: (a: number, b: number) => void;
    readonly __wbg_get_sealed_body: (a: number, b: number) => void;
    readonly __wbg_get_sealed_kind: (a: number) => number;
    readonly __wbg_publicprekey_free: (a: number, b: number) => void;
    readonly __wbg_sealed_free: (a: number, b: number) => void;
    readonly __wbg_set_publicprekey_id: (a: number, b: number) => void;
    readonly __wbg_set_publicprekey_key: (a: number, b: number, c: number) => void;
    readonly __wbg_set_publicprekey_signature: (a: number, b: number, c: number) => void;
    readonly __wbg_set_sealed_body: (a: number, b: number, c: number) => void;
    readonly __wbg_set_sealed_kind: (a: number, b: number) => void;
    readonly bundle_kyber: (a: number, b: number, c: number, d: number, e: number, f: number) => void;
    readonly bundle_new: (a: number, b: number, c: number) => number;
    readonly bundle_oneTime: (a: number, b: number, c: number, d: number) => void;
    readonly bundle_signed: (a: number, b: number, c: number, d: number, e: number, f: number) => void;
    readonly device_acceptGroupKey: (a: number, b: number, c: number, d: number, e: number, f: number) => void;
    readonly device_create: () => number;
    readonly device_createKyberPreKey: (a: number, b: number, c: number, d: number) => void;
    readonly device_createPreKeys: (a: number, b: number, c: number, d: number) => void;
    readonly device_createSignedPreKey: (a: number, b: number, c: number, d: number) => void;
    readonly device_decrypt: (a: number, b: number, c: number, d: number, e: number, f: number, g: number, h: number, i: number) => void;
    readonly device_dropGroupKey: (a: number, b: number, c: number, d: number, e: number) => void;
    readonly device_dropPreKeysBefore: (a: number, b: number) => void;
    readonly device_dropSession: (a: number, b: number, c: number, d: number) => void;
    readonly device_encrypt: (a: number, b: number, c: number, d: number, e: number, f: number, g: number, h: number, i: number) => void;
    readonly device_groupDecrypt: (a: number, b: number, c: number, d: number, e: number, f: number) => void;
    readonly device_groupEncrypt: (a: number, b: number, c: number, d: number, e: number, f: number, g: number, h: number) => void;
    readonly device_groupKey: (a: number, b: number, c: number, d: number, e: number, f: number) => void;
    readonly device_hasSession: (a: number, b: number, c: number, d: number, e: number) => void;
    readonly device_identityKey: (a: number, b: number) => void;
    readonly device_knownIdentity: (a: number, b: number, c: number, d: number) => void;
    readonly device_load: (a: number, b: any) => void;
    readonly device_registrationId: (a: number, b: number) => void;
    readonly device_startSession: (a: number, b: number, c: number, d: number, e: number, f: number, g: number, h: number) => void;
    readonly device_takeChanges: (a: number) => any;
    readonly __wbindgen_export: (a: number, b: number) => number;
    readonly __wbindgen_export2: (a: number, b: number, c: number, d: number) => number;
    readonly __wbindgen_export3: (a: number, b: number, c: number) => void;
    readonly __wbindgen_export4: (a: number) => void;
    readonly __wbindgen_export5: () => number;
    readonly __wbindgen_externrefs: WebAssembly.Table;
    readonly __wbindgen_add_to_stack_pointer: (a: number) => number;
    readonly __wbindgen_export6: (a: number) => void;
    readonly __wbindgen_export7: (a: number, b: number) => void;
    readonly __wbindgen_start: () => void;
}

export type SyncInitInput = BufferSource | WebAssembly.Module;

/**
 * Instantiates the given `module`, which can either be bytes or
 * a precompiled `WebAssembly.Module`.
 *
 * @param {{ module: SyncInitInput }} module - Passing `SyncInitInput` directly is deprecated.
 *
 * @returns {InitOutput}
 */
export function initSync(module: { module: SyncInitInput } | SyncInitInput): InitOutput;

/**
 * If `module_or_path` is {RequestInfo} or {URL}, makes a request and
 * for everything else, calls `WebAssembly.instantiate` directly.
 *
 * @param {{ module_or_path: InitInput | Promise<InitInput> }} module_or_path - Passing `InitInput` directly is deprecated.
 *
 * @returns {Promise<InitOutput>}
 */
export default function __wbg_init (module_or_path?: { module_or_path: InitInput | Promise<InitInput> } | InitInput | Promise<InitInput>): Promise<InitOutput>;
