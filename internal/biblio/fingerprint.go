package biblio

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// DigestOf 计算一段内容的 SHA-256 摘要（十六进制），
// 用于生成版本指纹与路径证据的输入哈希。
func DigestOf(content string) string {
	h := sha256.New()
	h.Write([]byte(content))
	return hex.EncodeToString(h.Sum(nil))
}

// DisciplineSet 是服务认可的学科前缀集合；未知学科拒绝登记。
// 跨学科标识冲突即指逻辑标识前缀不属于该学科。
var DisciplineSet = map[string]bool{
	"CHEM": true, // 化学
	"BIO":  true, // 生物学
	"PHYS": true, // 物理学
	"MATH": true, // 数学
	"MED":  true, // 医学
	"CS":   true, // 计算机科学
	"PSY":  true, // 心理学
	"STAT": true, // 统计学
}

// LookupDiscipline 将学科名映射为前缀；未收录返回空串。
func LookupDiscipline(name string) string {
	n := strings.ToUpper(strings.TrimSpace(name))
	if DisciplineSet[n] {
		return n
	}
	// 允许带全称映射的便捷入口，例如 "chemistry" -> CHEM。
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "chemistry":
		return "CHEM"
	case "biology":
		return "BIO"
	case "physics":
		return "PHYS"
	case "mathematics", "math":
		return "MATH"
	case "medicine":
		return "MED"
	case "computer science":
		return "CS"
	case "psychology":
		return "PSY"
	case "statistics":
		return "STAT"
	}
	return ""
}

// ValidDisciplineName 返回学科名是否可被识别。
// 同时接受规范前缀（CHEM）与全称（chemistry）。
func ValidDisciplineName(name string) bool {
	return LookupDiscipline(name) != ""
}

// FormatLabel 生成便于人读的文献标签：学科前缀 + 逻辑编号。
func FormatLabel(logicalID string) string {
	return fmt.Sprintf("文献[%s]", logicalID)
}
