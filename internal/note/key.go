package note

import (
	"crypto/rand"
	"fmt"
	"time"
)

// NewVersionKey 生成时间点 key：20060102150405-xxxx（可排序、唯一）
func NewVersionKey() (string, error) {
	b := make([]byte, 2)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%02x%02x",
		time.Now().UTC().Format("20060102150405"),
		b[0], b[1],
	), nil
}
