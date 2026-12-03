package importer

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/sha1"
	"errors"
)

var errUndecryptable = errors.New("can't decrypt this value")

type decryptor func(v []byte) ([]byte, error)

func cbcKey(password []byte, iterations int) []byte {
	key, _ := pbkdf2.Key(sha1.New, string(password), []byte("saltysalt"), iterations, 16)
	return key
}

func decryptCBC(key, data []byte) ([]byte, error) {
	if len(data) == 0 || len(data)%aes.BlockSize != 0 {
		return nil, errUndecryptable
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(data))
	cipher.NewCBCDecrypter(block, bytes.Repeat([]byte{' '}, aes.BlockSize)).CryptBlocks(out, data)
	pad := int(out[len(out)-1])
	if pad == 0 || pad > aes.BlockSize || pad > len(out) || !bytes.Equal(out[len(out)-pad:], bytes.Repeat([]byte{byte(pad)}, pad)) {
		return nil, errUndecryptable
	}
	return out[:len(out)-pad], nil
}

func decryptGCM(key, data []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(data) < gcm.NonceSize()+gcm.Overhead() {
		return nil, errUndecryptable
	}
	return gcm.Open(nil, data[:gcm.NonceSize()], data[gcm.NonceSize():], nil)
}

func cbcDecryptor(keys map[string][][]byte, plainOther bool) decryptor {
	return func(v []byte) ([]byte, error) {
		if len(v) < 3 {
			if plainOther {
				return v, nil
			}
			return nil, errUndecryptable
		}
		candidates, ok := keys[string(v[:3])]
		if !ok {
			if plainOther {
				return v, nil
			}
			return nil, errUndecryptable
		}
		for _, k := range candidates {
			if out, err := decryptCBC(k, v[3:]); err == nil {
				return out, nil
			}
		}
		return nil, errUndecryptable
	}
}
