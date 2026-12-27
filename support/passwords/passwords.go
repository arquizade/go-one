package passwords

import (
	"fmt"
	"sync"

	"github.com/alexedwards/argon2id"
)

func params() *argon2id.Params {
	return &argon2id.Params{
		Memory:      64 * 1024,
		Iterations:  3,
		Parallelism: 2,
		SaltLength:  16,
		KeyLength:   32,
	}
}

func Make(password string) (string, error) {
	return argon2id.CreateHash(password, params())
}

func Check(password, hash string) bool {
	match, err := argon2id.ComparePasswordAndHash(password, hash)

	return err == nil && match
}

//nolint:gochecknoglobals // Built once; hashing the dummy on every miss would slow login.
var dummy = sync.OnceValue(func() string {
	hash, err := argon2id.CreateHash("portal-dummy-password", params())
	if err != nil {
		panic(fmt.Sprintf("hash dummy password: %v", err))
	}

	return hash
})

func CheckMissing(password string) {
	if _, err := argon2id.ComparePasswordAndHash(password, dummy()); err != nil {
		return
	}
}
