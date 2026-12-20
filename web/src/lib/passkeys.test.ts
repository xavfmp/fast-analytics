import { describe, expect, it } from 'vitest';
import { assertionToJSON, attestationToJSON, bufToB64url, b64urlToBuf, creationOptions, passkeyErrorMessage, requestOptions } from './passkeys';

const bytes = (...n: number[]) => new Uint8Array(n).buffer;

describe('base64url', () => {
  it('round-trips arbitrary bytes without padding or +/', () => {
    const buf = bytes(251, 255, 254, 0, 1, 2, 3);
    const s = bufToB64url(buf);
    expect(s).toBe('-__-AAECAw');
    expect(new Uint8Array(b64urlToBuf(s))).toEqual(new Uint8Array(buf));
  });
});

describe('creationOptions', () => {
  it('decodes challenge, user id and excluded credentials', () => {
    const out = creationOptions({
      publicKey: {
        challenge: 'AQID', rp: { name: 'x', id: 'h' }, user: { id: 'BAUG', name: 'a@x.org', displayName: 'a@x.org' },
        pubKeyCredParams: [{ type: 'public-key', alg: -7 }],
        excludeCredentials: [{ type: 'public-key', id: 'BwgJ' }],
        authenticatorSelection: { residentKey: 'required', userVerification: 'required' },
      },
    });
    expect(new Uint8Array(out.challenge as ArrayBuffer)).toEqual(new Uint8Array([1, 2, 3]));
    expect(new Uint8Array(out.user.id as ArrayBuffer)).toEqual(new Uint8Array([4, 5, 6]));
    expect(new Uint8Array(out.excludeCredentials![0].id as ArrayBuffer)).toEqual(new Uint8Array([7, 8, 9]));
    expect(out.authenticatorSelection?.userVerification).toBe('required');
  });
  it('copes with no excluded credentials', () => {
    const out = creationOptions({ publicKey: { challenge: 'AQID', rp: { name: 'x' }, user: { id: 'BAUG', name: 'a', displayName: 'a' }, pubKeyCredParams: [] } });
    expect(out.excludeCredentials ?? []).toEqual([]);
  });
});

describe('requestOptions', () => {
  it('decodes the challenge and leaves allowCredentials empty for discoverable logins', () => {
    const out = requestOptions({ publicKey: { challenge: 'AQID', rpId: 'h', userVerification: 'required' } });
    expect(new Uint8Array(out.challenge as ArrayBuffer)).toEqual(new Uint8Array([1, 2, 3]));
    expect(out.allowCredentials ?? []).toEqual([]);
    expect(out.userVerification).toBe('required');
  });
});

describe('credential serialisation', () => {
  it('encodes an attestation for the server', () => {
    const cred = {
      id: 'AQID', rawId: bytes(1, 2, 3), type: 'public-key',
      response: { clientDataJSON: bytes(9), attestationObject: bytes(8), getTransports: () => ['internal'] },
    } as unknown as PublicKeyCredential;
    expect(attestationToJSON(cred)).toEqual({
      id: 'AQID', rawId: 'AQID', type: 'public-key',
      response: { clientDataJSON: 'CQ', attestationObject: 'CA', transports: ['internal'] },
    });
  });
  it('encodes an assertion for the server, with the user handle', () => {
    const cred = {
      id: 'AQID', rawId: bytes(1, 2, 3), type: 'public-key',
      response: { clientDataJSON: bytes(9), authenticatorData: bytes(7), signature: bytes(6), userHandle: bytes(5) },
    } as unknown as PublicKeyCredential;
    expect(assertionToJSON(cred)).toEqual({
      id: 'AQID', rawId: 'AQID', type: 'public-key',
      response: { clientDataJSON: 'CQ', authenticatorData: 'Bw', signature: 'Bg', userHandle: 'BQ' },
    });
  });
});

describe('passkeyErrorMessage', () => {
  it('turns browser and server failures into French messages', () => {
    expect(passkeyErrorMessage({ name: 'NotAllowedError' })).toBe('Opération annulée ou expirée.');
    expect(passkeyErrorMessage({ name: 'InvalidStateError' })).toBe('Cette clé est déjà enregistrée sur ce compte.');
    expect(passkeyErrorMessage({ status: 401 })).toBe('Passkey non reconnue ou refusée.');
    expect(passkeyErrorMessage({ status: 409 })).toBe('Nombre maximum de passkeys atteint.');
    expect(passkeyErrorMessage(new Error('boom'))).toBe('Opération impossible, réessayez.');
  });
});
