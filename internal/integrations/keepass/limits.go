package keepass

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/credentials"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/vaultkit"
)

// An uploaded database chooses its own key-derivation cost. These bounds keep
// one upload from taking the server's memory or CPU: they are well above what
// KeePass and KeePassXC pick by default (64 MiB of Argon2, about a second).
const (
	maxArgon2Memory    = 512 << 20
	maxArgon2Work      = 8192 // MiB × iterations
	maxArgon2Lanes     = 16
	maxAESRounds       = 100_000_000
	maxOpening         = 2
	cacheTTL           = 5 * time.Minute
	maxCachedDatabases = 16
)

var errTooCostly = errors.New("This KeePass database asks for more key-derivation work than NeoAgent allows. Lower its encryption settings (KeePassXC: Database › Security) and upload it again.")

const (
	sig1, sig2       = 0x9AA2D903, 0xB54BFB67
	headerKDF3Rounds = 6
	headerKDF4Params = 11
)

// checkCost reads the key-derivation settings from the file's header and
// refuses settings past the bounds, before any key is derived.
func checkCost(raw []byte) error {
	r := bytes.NewReader(raw)
	var head struct {
		Sig1, Sig2   uint32
		Minor, Major uint16
	}
	if binary.Read(r, binary.LittleEndian, &head) != nil || head.Sig1 != sig1 || head.Sig2 != sig2 {
		return errOpen
	}
	for {
		var id uint8
		if binary.Read(r, binary.LittleEndian, &id) != nil {
			return errOpen
		}
		var size uint32
		if head.Major >= 4 {
			if binary.Read(r, binary.LittleEndian, &size) != nil {
				return errOpen
			}
		} else {
			var short uint16
			if binary.Read(r, binary.LittleEndian, &short) != nil {
				return errOpen
			}
			size = uint32(short)
		}
		if int64(size) > int64(r.Len()) {
			return errOpen
		}
		data := make([]byte, size)
		if _, err := r.Read(data); err != nil && size > 0 {
			return errOpen
		}
		switch {
		case id == 0:
			return nil
		case id == headerKDF3Rounds && len(data) == 8:
			if binary.LittleEndian.Uint64(data) > maxAESRounds {
				return errTooCostly
			}
		case id == headerKDF4Params:
			if err := checkKDFParams(data); err != nil {
				return err
			}
		}
	}
}

// checkKDFParams reads the KDBX 4 variant dictionary of the KDF settings.
func checkKDFParams(data []byte) error {
	r := bytes.NewReader(data)
	var version uint16
	if binary.Read(r, binary.LittleEndian, &version) != nil {
		return errOpen
	}
	values := map[string][]byte{}
	for {
		kind, err := r.ReadByte()
		if err != nil {
			return errOpen
		}
		if kind == 0 {
			break
		}
		var keyLen, valLen int32
		if binary.Read(r, binary.LittleEndian, &keyLen) != nil || keyLen < 0 || int(keyLen) > r.Len() {
			return errOpen
		}
		key := make([]byte, keyLen)
		r.Read(key)
		if binary.Read(r, binary.LittleEndian, &valLen) != nil || valLen < 0 || int(valLen) > r.Len() {
			return errOpen
		}
		value := make([]byte, valLen)
		r.Read(value)
		values[string(key)] = value
	}
	u64 := func(k string) uint64 {
		switch v := values[k]; len(v) {
		case 8:
			return binary.LittleEndian.Uint64(v)
		case 4:
			return uint64(binary.LittleEndian.Uint32(v))
		}
		return 0
	}
	if rounds := u64("R"); rounds > maxAESRounds {
		return errTooCostly
	}
	memory, iterations, lanes := u64("M"), u64("I"), u64("P")
	if memory > maxArgon2Memory || lanes > maxArgon2Lanes || iterations > maxArgon2Work ||
		(memory>>20)*iterations > maxArgon2Work {
		return errTooCostly
	}
	return nil
}

// opening bounds how many databases derive keys at once.
var opening = make(chan struct{}, maxOpening)

type opened struct {
	account string
	items   []credentials.Item
	expires time.Time
}

// cache keeps a recently opened database's entries for a few minutes, so
// listing and filling do not derive the key on every read. It is keyed by a
// hash of the settings, so a new upload or password is a new entry, and it
// lives only in memory.
type cache struct {
	mu      sync.Mutex
	entries map[[32]byte]opened
}

func settingsKey(cfg vaultkit.Config) [32]byte {
	h := sha256.New()
	for _, k := range []string{"database", "password", "keyFile"} {
		h.Write([]byte(cfg[k]))
		h.Write([]byte{0})
	}
	var key [32]byte
	copy(key[:], h.Sum(nil))
	return key
}

func (c *cache) get(key [32]byte, now time.Time) (opened, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok || now.After(e.expires) {
		delete(c.entries, key)
		return opened{}, false
	}
	return e, true
}

func (c *cache) put(key [32]byte, e opened, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = map[[32]byte]opened{}
	}
	for k, old := range c.entries {
		if now.After(old.expires) {
			delete(c.entries, k)
		}
	}
	for len(c.entries) >= maxCachedDatabases {
		var oldest [32]byte
		first := true
		for k, old := range c.entries {
			if first || old.expires.Before(c.entries[oldest].expires) {
				oldest, first = k, false
			}
		}
		delete(c.entries, oldest)
	}
	c.entries[key] = e
}

// wait takes an opening slot, or gives up with the request.
func wait(ctx context.Context) (func(), error) {
	select {
	case opening <- struct{}{}:
		return func() { <-opening }, nil
	case <-ctx.Done():
		return nil, errors.New("KeePass is busy opening other databases. Try again in a moment.")
	}
}
