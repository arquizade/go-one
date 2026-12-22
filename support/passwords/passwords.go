package passwords

import (
	"sync"

	"github.com/alexedwards/argon2id"
)

var params = &argon2id.Params{
	Memory:      64 * 1024,
	Iterations:  3,
	Parallelism: 2,
	SaltLength:  16,
	KeyLength:   32,
}

func Make(password string) (string, error) {
	return argon2id.CreateHash(password, params)
}

func Check(password, hash string) bool {
	match, err := argon2id.ComparePasswordAndHash(password, hash)

	return err == nil && match
}

var dummy = sync.OnceValue(func() string {
	hash, _ := argon2id.CreateHash("portal-dummy-password", params)

	return hash
})

func CheckMissing(password string) {
	_, _ = argon2id.ComparePasswordAndHash(password, dummy())
}
