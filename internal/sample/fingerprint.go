package sample

import (
	"crypto/sha256"
	"encoding/hex"
)

// hashString 计算字符串的 SHA-256 十六进制摘要（指纹幂等基础）。
// 不混入时间戳：指纹必须由输入内容唯一决定，否则相同观测会得到不同指纹，
// 幂等查询永远落空而被迫走写入路径。
func hashString(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
