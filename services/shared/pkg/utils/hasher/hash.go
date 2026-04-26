package hasher

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

var (
	ErrInvalidHash         = errors.New("invalid encoded hash")
	ErrIncompatibleVersion = errors.New("incompatible argon2 version")
	ErrInvalidConfig       = errors.New("invalid argon2id config")
)

var _ PasswordHasher = (*Argon2idHasher)(nil)

type PasswordHasher interface {
	HashPassword(password string) (string, error)
	ComparePassword(password, encodedHash string) (bool, error)
}

type Config struct {
	Time    uint32
	Memory  uint32
	Threads uint8
	KeyLen  uint32
	SaltLen uint32
}

func DefaultConfig() Config {
	return Config{
		Time:    1,
		Memory:  64 * 1024,
		Threads: 4,
		KeyLen:  32,
		SaltLen: 16,
	}
}

func (c Config) withDefaults() Config {
	def := DefaultConfig()

	if c.Time == 0 {
		c.Time = def.Time
	}
	if c.Memory == 0 {
		c.Memory = def.Memory
	}
	if c.Threads == 0 {
		c.Threads = def.Threads
	}
	if c.KeyLen == 0 {
		c.KeyLen = def.KeyLen
	}
	if c.SaltLen == 0 {
		c.SaltLen = def.SaltLen
	}

	return c
}

func (c Config) Validate() error {
	switch {
	case c.Time == 0:
		return fmt.Errorf("%w: time must be > 0", ErrInvalidConfig)
	case c.Memory == 0:
		return fmt.Errorf("%w: memory must be > 0", ErrInvalidConfig)
	case c.Threads == 0:
		return fmt.Errorf("%w: threads must be > 0", ErrInvalidConfig)
	case c.KeyLen == 0:
		return fmt.Errorf("%w: key length must be > 0", ErrInvalidConfig)
	case c.SaltLen == 0:
		return fmt.Errorf("%w: salt length must be > 0", ErrInvalidConfig)
	default:
		return nil
	}
}

type Argon2idHasher struct {
	cfg Config
}

func NewHasher(cfg Config) (*Argon2idHasher, error) {
	cfg = cfg.withDefaults()

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &Argon2idHasher{
		cfg: cfg,
	}, nil
}

func (h *Argon2idHasher) HashPassword(password string) (string, error) {
	salt := make([]byte, h.cfg.SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		h.cfg.Time,
		h.cfg.Memory,
		h.cfg.Threads,
		h.cfg.KeyLen,
	)

	return encodeHash(hash, salt, h.cfg), nil
}

func (h *Argon2idHasher) ComparePassword(password, encodedHash string) (bool, error) {
	decoded, err := decodeHash(encodedHash)
	if err != nil {
		return false, err
	}

	comparisonHash := argon2.IDKey(
		[]byte(password),
		decoded.salt,
		decoded.time,
		decoded.memory,
		decoded.threads,
		uint32(len(decoded.hash)),
	)

	return subtle.ConstantTimeCompare(decoded.hash, comparisonHash) == 1, nil
}

type decodedHash struct {
	salt    []byte
	hash    []byte
	time    uint32
	memory  uint32
	threads uint8
}

func encodeHash(hash, salt []byte, cfg Config) string {
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		cfg.Memory,
		cfg.Time,
		cfg.Threads,
		b64Salt,
		b64Hash,
	)
}

func decodeHash(encodedHash string) (*decodedHash, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return nil, ErrInvalidHash
	}

	if parts[1] != "argon2id" {
		return nil, ErrInvalidHash
	}

	version, err := parseVersion(parts[2])
	if err != nil {
		return nil, err
	}
	if version != argon2.Version {
		return nil, ErrIncompatibleVersion
	}

	memory, time, threads, err := parseParams(parts[3])
	if err != nil {
		return nil, err
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) == 0 {
		return nil, ErrInvalidHash
	}

	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(hash) == 0 {
		return nil, ErrInvalidHash
	}

	return &decodedHash{
		salt:    salt,
		hash:    hash,
		time:    time,
		memory:  memory,
		threads: threads,
	}, nil
}

func parseVersion(raw string) (int, error) {
	key, value, ok := strings.Cut(raw, "=")
	if !ok || key != "v" || value == "" {
		return 0, ErrInvalidHash
	}

	version, err := strconv.Atoi(value)
	if err != nil {
		return 0, ErrInvalidHash
	}

	return version, nil
}

func parseParams(raw string) (memory, time uint32, threads uint8, err error) {
	parts := strings.Split(raw, ",")
	if len(parts) != 3 {
		return 0, 0, 0, ErrInvalidHash
	}

	for _, part := range parts {
		key, value, ok := strings.Cut(part, "=")
		if !ok || value == "" {
			return 0, 0, 0, ErrInvalidHash
		}

		switch key {
		case "m":
			v, parseErr := strconv.ParseUint(value, 10, 32)
			if parseErr != nil || v == 0 {
				return 0, 0, 0, ErrInvalidHash
			}
			memory = uint32(v)

		case "t":
			v, parseErr := strconv.ParseUint(value, 10, 32)
			if parseErr != nil || v == 0 {
				return 0, 0, 0, ErrInvalidHash
			}
			time = uint32(v)

		case "p":
			v, parseErr := strconv.ParseUint(value, 10, 8)
			if parseErr != nil || v == 0 {
				return 0, 0, 0, ErrInvalidHash
			}
			threads = uint8(v)

		default:
			return 0, 0, 0, ErrInvalidHash
		}
	}

	if memory == 0 || time == 0 || threads == 0 {
		return 0, 0, 0, ErrInvalidHash
	}

	return memory, time, threads, nil
}
