package converter

import "encoding/json"

func MapStringStringToBytes(m map[string]string) []byte {
	if len(m) == 0 {
		return nil
	}
	b, _ := json.Marshal(m)
	return b
}

func BytesToMapStringString(b []byte) map[string]string {
	if len(b) == 0 {
		return nil
	}
	var m map[string]string
	_ = json.Unmarshal(b, &m)
	return m
}

func StringSliceToBytes(s []string) []byte {
	if len(s) == 0 {
		return nil
	}
	b, _ := json.Marshal(s)
	return b
}

func BytesToStringSlice(b []byte) []string {
	if len(b) == 0 {
		return nil
	}
	var s []string
	_ = json.Unmarshal(b, &s)
	return s
}
