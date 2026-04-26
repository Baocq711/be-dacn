package converter

import "github.com/google/uuid"

func StringToUUID(s string) uuid.UUID {
	id, _ := uuid.Parse(s)
	return id
}

func UUIDToString(id uuid.UUID) string {
	return id.String()
}
