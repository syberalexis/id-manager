package secret

import "testing"

func TestEncryptDecryptRoundTrip(t *testing.T) {
	c, err := New([]byte("a-key"))
	if err != nil {
		t.Fatal(err)
	}
	enc, err := c.Encrypt("s3cr3t-bind-pw")
	if err != nil {
		t.Fatal(err)
	}
	if !Encrypted(enc) {
		t.Fatalf("expected ciphertext to be tagged, got %q", enc)
	}
	if enc == "s3cr3t-bind-pw" {
		t.Fatal("value stored in clear")
	}
	dec, err := c.Decrypt(enc)
	if err != nil || dec != "s3cr3t-bind-pw" {
		t.Fatalf("round-trip failed: %q (err=%v)", dec, err)
	}
}

func TestEmptyStaysEmpty(t *testing.T) {
	c, _ := New([]byte("k"))
	if enc, _ := c.Encrypt(""); enc != "" {
		t.Errorf("empty encrypt = %q, want empty", enc)
	}
}

func TestPlaintextPassesThrough(t *testing.T) {
	c, _ := New([]byte("k"))
	// values written before encryption was enabled have no tag and are returned as-is
	if got, err := c.Decrypt("legacy-plain"); err != nil || got != "legacy-plain" {
		t.Errorf("got %q (err=%v), want legacy-plain", got, err)
	}
}

func TestWrongKeyFailsToDecrypt(t *testing.T) {
	a, _ := New([]byte("key-a"))
	b, _ := New([]byte("key-b"))
	enc, _ := a.Encrypt("hello")
	if _, err := b.Decrypt(enc); err == nil {
		t.Error("expected decryption with a different key to fail")
	}
}
