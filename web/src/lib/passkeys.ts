import { tr } from './i18n';

// Glue between the server's WebAuthn JSON (base64url strings) and the browser's
// WebAuthn API (ArrayBuffers).

export function b64urlToBuf(s: string): ArrayBuffer {
  const b64 = s.replace(/-/g, '+').replace(/_/g, '/') + '='.repeat((4 - (s.length % 4)) % 4);
  const bin = atob(b64);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out.buffer;
}

export function bufToB64url(buf: ArrayBuffer): string {
  let bin = '';
  for (const b of new Uint8Array(buf)) bin += String.fromCharCode(b);
  return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type Json = any;

const descriptors = (list: Json[] | undefined): PublicKeyCredentialDescriptor[] =>
  (list ?? []).map((c) => ({ ...c, id: b64urlToBuf(c.id) }));

export function creationOptions(json: Json): PublicKeyCredentialCreationOptions {
  const pk = json.publicKey;
  return {
    ...pk,
    challenge: b64urlToBuf(pk.challenge),
    user: { ...pk.user, id: b64urlToBuf(pk.user.id) },
    excludeCredentials: descriptors(pk.excludeCredentials),
  };
}

export function requestOptions(json: Json): PublicKeyCredentialRequestOptions {
  const pk = json.publicKey;
  return { ...pk, challenge: b64urlToBuf(pk.challenge), allowCredentials: descriptors(pk.allowCredentials) };
}

export function attestationToJSON(cred: PublicKeyCredential): Json {
  const r = cred.response as AuthenticatorAttestationResponse;
  return {
    id: cred.id,
    rawId: bufToB64url(cred.rawId),
    type: cred.type,
    response: {
      clientDataJSON: bufToB64url(r.clientDataJSON),
      attestationObject: bufToB64url(r.attestationObject),
      transports: r.getTransports?.() ?? [],
    },
  };
}

export function assertionToJSON(cred: PublicKeyCredential): Json {
  const r = cred.response as AuthenticatorAssertionResponse;
  return {
    id: cred.id,
    rawId: bufToB64url(cred.rawId),
    type: cred.type,
    response: {
      clientDataJSON: bufToB64url(r.clientDataJSON),
      authenticatorData: bufToB64url(r.authenticatorData),
      signature: bufToB64url(r.signature),
      userHandle: r.userHandle ? bufToB64url(r.userHandle) : null,
    },
  };
}

export const passkeysSupported = () => typeof window !== 'undefined' && !!window.PublicKeyCredential && !!navigator.credentials;

export function passkeyErrorMessage(err: unknown): string {
  const e = err as { name?: string; status?: number };
  if (e?.name === 'NotAllowedError' || e?.name === 'AbortError') return tr('Opération annulée ou expirée.');
  if (e?.name === 'InvalidStateError') return tr('Cette clé est déjà enregistrée sur ce compte.');
  if (e?.status === 401) return tr('Passkey non reconnue ou refusée.');
  if (e?.status === 409) return tr('Nombre maximum de passkeys atteint.');
  return tr('Opération impossible, réessayez.');
}
