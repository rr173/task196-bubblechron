package sample

import (
	"crypto/sha256"
	"encoding/hex"
)

// hashString 计算字符串的 SHA-256 十六进制摘要（指纹幂等基础）。
func hashString(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
