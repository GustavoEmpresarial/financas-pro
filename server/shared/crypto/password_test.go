package crypto

import "testing"

func TestHashAndComparePassword(t *testing.T) {
	plain := "s3nha-forte"
	hash, err := HashPassword(plain)
	if err != nil {
		t.Fatal(err)
	}
	if hash == "" || hash == plain {
		t.Fatalf("hash suspeito: %q", hash)
	}
	if !ComparePassword(plain, hash) {
		t.Fatal("senha correta deveria bater")
	}
	if ComparePassword("outra", hash) {
		t.Fatal("senha errada nao deveria bater")
	}
	if ComparePassword(plain, "nao-e-bcrypt") {
		t.Fatal("hash invalido nao deveria bater")
	}
}

func TestHashPasswordUnico(t *testing.T) {
	a, err := HashPassword("igual")
	if err != nil {
		t.Fatal(err)
	}
	b, err := HashPassword("igual")
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Fatal("dois hashes da mesma senha nao devem ser iguais (salt)")
	}
	if !ComparePassword("igual", a) || !ComparePassword("igual", b) {
		t.Fatal("ambos os hashes deveriam validar")
	}
}
