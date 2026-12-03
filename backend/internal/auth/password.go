package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Parameter awal MASTER.md §5.2; setel agar ± 250-500 ms di server produksi.
const (
	argonMemoryKiB   = 64 * 1024
	argonIterations  = 3
	argonParallelism = 2
	argonSaltLen     = 16
	argonKeyLen      = 32
)

// Kata sandi awal (D53) tersusun dari nama depan dan tahun, sehingga siapa pun yang tahu formatnya bisa
// menebaknya tanpa memecahkan hash; biaya hash tinggi tidak menambah perlindungan. Perlindungannya adalah
// masa tenggang 2 hari dan wajib ganti saat login pertama. Parameter ringan ini membuat impor massal ratusan
// Pejuang selesai dalam satu request. Kata sandi pilihan sendiri tetap memakai parameter penuh di atas.
const (
	initialArgonMemoryKiB   = 4 * 1024
	initialArgonIterations  = 1
	initialArgonParallelism = 1
)

// HashPassword menghasilkan string format PHC: $argon2id$v=19$m=..,t=..,p=..$salt$hash.
func HashPassword(password string) (string, error) {
	return hashArgon2(password, argonMemoryKiB, argonIterations, argonParallelism)
}

// HashInitialPassword meng-hash kata sandi awal dengan parameter ringan (lihat di atas).
func HashInitialPassword(password string) (string, error) {
	return hashArgon2(password, initialArgonMemoryKiB, initialArgonIterations, initialArgonParallelism)
}

func hashArgon2(password string, memory, iterations uint32, parallelism uint8) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, argonKeyLen)
	enc := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memory, iterations, parallelism,
		enc.EncodeToString(salt), enc.EncodeToString(key)), nil
}

// VerifyPassword memakai parameter yang tersimpan di hash, sehingga parameter bisa dinaikkan
// tanpa membatalkan hash lama.
func VerifyPassword(password, encoded string) (bool, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errors.New("format hash tidak dikenal")
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, errors.New("versi argon2 tidak didukung")
	}
	var memory, iterations uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil {
		return false, fmt.Errorf("parameter argon2: %w", err)
	}
	enc := base64.RawStdEncoding
	salt, err := enc.DecodeString(parts[4])
	if err != nil {
		return false, fmt.Errorf("salt: %w", err)
	}
	want, err := enc.DecodeString(parts[5])
	if err != nil {
		return false, fmt.Errorf("hash: %w", err)
	}
	got := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
