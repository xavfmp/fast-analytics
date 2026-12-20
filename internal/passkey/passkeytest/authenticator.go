// Package passkeytest is a software WebAuthn authenticator for tests: it answers
// registration and login requests the way a device would.
package passkeytest

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"

	"github.com/go-webauthn/webauthn/protocol"
)

// authenticator is a software WebAuthn authenticator (ES256, "none"
// attestation) good enough to drive the server through full ceremonies.
// Authenticator is a software authenticator (ES256, "none" attestation).
type Authenticator struct {
	key        *ecdsa.PrivateKey
	credID     []byte
	userHandle []byte
	rpID       string
	counter    uint32
	NoUV       bool // simulate a device that did not verify the user
	Origin     string
}

// New returns an authenticator that believes it talks to origin / rpID.
func New(origin, rpID string) *Authenticator {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	id := make([]byte, 32)
	rand.Read(id)
	return &Authenticator{key: k, credID: id, Origin: origin, rpID: rpID}
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// minimal CBOR encoding, enough for the structures below
func cborHead(major byte, n int) []byte {
	switch {
	case n < 24:
		return []byte{major<<5 | byte(n)}
	case n < 256:
		return []byte{major<<5 | 24, byte(n)}
	default:
		return []byte{major<<5 | 25, byte(n >> 8), byte(n)}
	}
}
func cborText(s string) []byte  { return append(cborHead(3, len(s)), s...) }
func cborBytes(b []byte) []byte { return append(cborHead(2, len(b)), b...) }
func cborInt(n int) []byte {
	if n >= 0 {
		return cborHead(0, n)
	}
	return cborHead(1, -1-n)
}

func (a *Authenticator) flags(extra byte) byte {
	f := byte(0x01) | extra // user present
	if !a.NoUV {
		f |= 0x04
	}
	return f
}

func (a *Authenticator) clientData(typ, challenge string) []byte {
	b, _ := json.Marshal(map[string]any{"type": typ, "challenge": challenge, "origin": a.Origin, "crossOrigin": false})
	return b
}

func (a *Authenticator) rpHash() []byte {
	h := sha256.Sum256([]byte(a.rpID))
	return h[:]
}

// create answers a registration request with a "none" attestation.
// Create answers a registration request; the result is the request body to send back.
func (a *Authenticator) Create(opts *protocol.CredentialCreation) []byte {
	pad := func(b []byte) []byte { return append(make([]byte, 32-len(b)), b...) }
	x, y := a.key.PublicKey.X.Bytes(), a.key.PublicKey.Y.Bytes()
	cose := []byte{0xa5}
	cose = append(cose, cborInt(1)...)
	cose = append(cose, cborInt(2)...)
	cose = append(cose, cborInt(3)...)
	cose = append(cose, cborInt(-7)...)
	cose = append(cose, cborInt(-1)...)
	cose = append(cose, cborInt(1)...)
	cose = append(cose, cborInt(-2)...)
	cose = append(cose, cborBytes(pad(x))...)
	cose = append(cose, cborInt(-3)...)
	cose = append(cose, cborBytes(pad(y))...)

	auth := append([]byte{}, a.rpHash()...)
	auth = append(auth, a.flags(0x40), 0, 0, 0, 0)
	auth = append(auth, make([]byte, 16)...) // aaguid
	auth = append(auth, byte(len(a.credID)>>8), byte(len(a.credID)))
	auth = append(auth, a.credID...)
	auth = append(auth, cose...)

	obj := []byte{0xa3}
	obj = append(obj, cborText("fmt")...)
	obj = append(obj, cborText("none")...)
	obj = append(obj, cborText("attStmt")...)
	obj = append(obj, 0xa0)
	obj = append(obj, cborText("authData")...)
	obj = append(obj, cborBytes(auth)...)

	rawID, _ := json.Marshal(opts.Response.User.ID) // a base64url string in the options JSON
	var idStr string
	json.Unmarshal(rawID, &idStr)
	a.userHandle, _ = base64.RawURLEncoding.DecodeString(idStr)
	cd := a.clientData("webauthn.create", opts.Response.Challenge.String())
	body, _ := json.Marshal(map[string]any{
		"id": b64(a.credID), "rawId": b64(a.credID), "type": "public-key",
		"response": map[string]any{"clientDataJSON": b64(cd), "attestationObject": b64(obj)},
	})
	return body
}

// get answers a login request with an assertion.
// Get answers a login request with an assertion.
func (a *Authenticator) Get(opts *protocol.CredentialAssertion) []byte {
	a.counter++
	auth := append([]byte{}, a.rpHash()...)
	auth = append(auth, a.flags(0))
	var c [4]byte
	binary.BigEndian.PutUint32(c[:], a.counter)
	auth = append(auth, c[:]...)
	cd := a.clientData("webauthn.get", opts.Response.Challenge.String())
	h := sha256.Sum256(cd)
	sum := sha256.Sum256(append(append([]byte{}, auth...), h[:]...))
	sig, _ := ecdsa.SignASN1(rand.Reader, a.key, sum[:])
	body, _ := json.Marshal(map[string]any{
		"id": b64(a.credID), "rawId": b64(a.credID), "type": "public-key",
		"response": map[string]any{
			"clientDataJSON": b64(cd), "authenticatorData": b64(auth), "signature": b64(sig), "userHandle": b64(a.userHandle),
		},
	})
	return body
}

// UserHandle returns the user handle learned at registration.
func (a *Authenticator) UserHandle() []byte { return a.userHandle }

// SetUserHandle overrides the user handle the authenticator will present.
func (a *Authenticator) SetUserHandle(h []byte) { a.userHandle = h }
