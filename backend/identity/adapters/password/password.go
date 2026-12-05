package password

import "golang.org/x/crypto/bcrypt"

type Hasher struct{ dummy []byte }

func New() (*Hasher, error) {
	h, err := bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing"), 12)
	return &Hasher{dummy: h}, err
}
func (h *Hasher) Hash(password string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(password), 12)
}
func (h *Hasher) Verify(hash []byte, password string) bool {
	missing := len(hash) == 0
	if missing {
		hash = h.dummy
	}
	return bcrypt.CompareHashAndPassword(hash, []byte(password)) == nil && !missing
}
