package crypto

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncryptor_MustHelpers(t *testing.T) {
	enc, err := NewEncryptor("must-helper-key")
	require.NoError(t, err)

	cipher := enc.MustEncrypt("secret-value")
	assert.True(t, IsEncrypted(cipher))
	assert.Equal(t, "secret-value", enc.MustDecrypt(cipher))

	assert.Panics(t, func() {
		enc.MustDecrypt("enc:!!!bad-base64!!!")
	})
}

func TestGlobalEncryptor_Helpers(t *testing.T) {
	err := InitGlobalEncryptor("global-test-key", true)
	require.NoError(t, err)

	enc := GetGlobalEncryptor()
	require.NotNil(t, enc)

	// Calling EncryptIfNeeded / DecryptIfNeeded with initialized encryptor
	c, err := EncryptIfNeeded("hello")
	require.NoError(t, err)
	p, err := DecryptIfNeeded(c)
	require.NoError(t, err)
	assert.Equal(t, "hello", p)

	// Empty-key (no-op) global encryptor branch
	prev := globalEncryptor
	t.Cleanup(func() { globalEncryptor = prev })

	globalEncryptor = nil
	eNil := GetGlobalEncryptor()
	require.NotNil(t, eNil)
	c2, err := EncryptIfNeeded("plain")
	require.NoError(t, err)
	assert.Equal(t, "plain", c2)
	p2, err := DecryptIfNeeded("plain")
	require.NoError(t, err)
	assert.Equal(t, "plain", p2)
}

func TestPayload_ErrorsAndMustHelpers(t *testing.T) {
	err := InitGlobalEncryptor("payload-extra-key", true)
	require.NoError(t, err)

	// Unmarshalable payload
	_, err = EncryptPayload(map[string]interface{}{
		"bad": make(chan int),
	})
	require.Error(t, err)

	assert.Panics(t, func() {
		MustEncryptPayload(map[string]interface{}{"bad": make(chan int)})
	})

	// Missing / wrong type _encrypted_config
	_, err = DecryptPayload(map[string]interface{}{
		IsEncryptedKey:     true,
		EncryptedConfigKey: 12345,
	})
	require.Error(t, err)

	assert.Panics(t, func() {
		MustDecryptPayload(map[string]interface{}{
			IsEncryptedKey:     true,
			EncryptedConfigKey: 12345,
		})
	})

	// Decryption failure (corrupted ciphertext)
	_, err = DecryptPayload(map[string]interface{}{
		IsEncryptedKey:     true,
		EncryptedConfigKey: "enc:!!!invalid!!!",
	})
	require.Error(t, err)

	// Valid JSON unmarshal failure after decrypt
	if len(GetGlobalEncryptor().key) > 0 {
		notJSON, err := EncryptIfNeeded("not-json{{{")
		require.NoError(t, err)
		_, err = DecryptPayload(map[string]interface{}{
			IsEncryptedKey:     true,
			EncryptedConfigKey: notJSON,
		})
		require.Error(t, err)
	}

	// MustEncryptPayload / MustDecryptPayload happy path
	enc := MustEncryptPayload(map[string]interface{}{"k": "v"})
	dec := MustDecryptPayload(enc)
	assert.Equal(t, "v", dec["k"])
}
