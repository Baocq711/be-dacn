package seed

import (
	"crypto/sha256"
	"encoding/binary"

	"github.com/google/uuid"
)

// baseTimestampMs là mốc 2024-01-01T00:00:00Z (Unix milli) dùng cho 48 bit timestamp
// của UUID v7. Cố định để mọi lần seed cho ra cùng giá trị.
const baseTimestampMs uint64 = 1704067200000

// DeterministicV7 trả về UUID v7 hợp lệ, cố định theo (namespace, index).
// 48 bit timestamp = baseTimestampMs + index để monotonic trong namespace.
// 80 bit còn lại = SHA-256(namespace + "|" + index) với version=7 và variant=10.
func DeterministicV7(namespace string, index int) uuid.UUID {
	ts := baseTimestampMs + uint64(index)

	var key [8]byte
	binary.BigEndian.PutUint64(key[:], uint64(index))
	payload := make([]byte, 0, len(namespace)+1+len(key))
	payload = append(payload, namespace...)
	payload = append(payload, '|')
	payload = append(payload, key[:]...)
	sum := sha256.Sum256(payload)

	var id uuid.UUID
	id[0] = byte(ts >> 40)
	id[1] = byte(ts >> 32)
	id[2] = byte(ts >> 24)
	id[3] = byte(ts >> 16)
	id[4] = byte(ts >> 8)
	id[5] = byte(ts)
	id[6] = 0x70 | (sum[6] & 0x0F)
	id[7] = sum[7]
	id[8] = 0x80 | (sum[8] & 0x3F)
	copy(id[9:], sum[9:16])
	return id
}

// DeterministicV7Slice trả về slice gồm count UUID v7 cố định cho namespace.
func DeterministicV7Slice(namespace string, count int) []uuid.UUID {
	ids := make([]uuid.UUID, count)
	for i := 0; i < count; i++ {
		ids[i] = DeterministicV7(namespace, i)
	}
	return ids
}
