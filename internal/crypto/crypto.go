package crypto

import (
        "crypto/ed25519"
        "crypto/rand"
        "crypto/sha256"
        "io"

        "golang.org/x/crypto/chacha20poly1305"
        "golang.org/x/crypto/curve25519"
        "golang.org/x/crypto/hkdf"
)

func GenerateKeys() ([]byte, []byte, []byte, []byte, error) {
        pubEd, privEd, err := ed25519.GenerateKey(rand.Reader)
        if err != nil {
                return nil, nil, nil, nil, err
        }

        privX := make([]byte, curve25519.ScalarSize)
        if _, err := io.ReadFull(rand.Reader, privX); err != nil {
                return nil, nil, nil, nil, err
        }
        
        pubX, err := curve25519.X25519(privX, curve25519.Basepoint)
        if err != nil {
                return nil, nil, nil, nil, err
        }

        return pubEd, privEd, pubX, privX, nil
}

func DeriveSharedKey(privKeyX, peerPubKeyX []byte) ([]byte, error) {
        sharedSecret, err := curve25519.X25519(privKeyX, peerPubKeyX)
        if err != nil {
                return nil, err
        }

        kdf := hkdf.New(sha256.New, sharedSecret, nil, []byte("CHAT_APP_PROTOCOL"))
        key := make([]byte, 32)
        if _, err := io.ReadFull(kdf, key); err != nil {
                return nil, err
        }

        return key, nil
}

func Encrypt(key, plaintext []byte) ([]byte, []byte, error) {
        aead, err := chacha20poly1305.New(key)
        if err != nil {
                return nil, nil, err
        }

        nonce := make([]byte, aead.NonceSize())
        if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
                return nil, nil, err
        }

        ciphertext := aead.Seal(nil, nonce, plaintext, nil)
        return ciphertext, nonce, nil
}

func Decrypt(key, ciphertext, nonce []byte) ([]byte, error) {
        aead, err := chacha20poly1305.New(key)
        if err != nil {
                return nil, err
        }

        return aead.Open(nil, nonce, ciphertext, nil)
}

func Sign(privKeyEd ed25519.PrivateKey, message []byte) []byte {
        return ed25519.Sign(privKeyEd, message)
}

func Verify(pubKeyEd ed25519.PublicKey, message, signature []byte) bool {
        return ed25519.Verify(pubKeyEd, message, signature)
}