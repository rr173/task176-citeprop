package model

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// ProofEdge 是路径证据中的一步：引用边及其分类。
type ProofEdge struct {
	EdgeID   int64  `json:"edge_id"`
	Relation string `json:"relation"`
	From     string `json:"from"` // 源断言 claimKey@version
	To       string `json:"to"`   // 目标断言 claimKey@version
}

// ImpactProof 是一条影响的可审计传播路径：从被更正断言到受影响断言
// 的引用边序列。路径可被裁剪（pruned）以只保留直接证据。
type ImpactProof struct {
	RootAssertion  string      `json:"root_assertion"` // 被更正断言
	TargetAssertion string     `json:"target_assertion"`
	Edges          []ProofEdge `json:"edges"`
	Level          Level       `json:"level"`
	Pruned         bool        `json:"pruned"`
	CycleTruncated bool        `json:"cycle_truncated"`
}

// Fingerprint 计算路径证据的 SHA-256 指纹。
func (p *ImpactProof) Fingerprint() string {
	h := sha256.New()
	fmt.Fprintf(h, "%s|%s|%s|%t", p.RootAssertion, p.TargetAssertion, p.Level, p.Pruned)
	for _, e := range p.Edges {
		fmt.Fprintf(h, "|%d:%s:%s:%s", e.EdgeID, e.Relation, e.From, e.To)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// AssertionKey 生成断言展示键：claimKey@versionID。
func AssertionKey(claimKey string, versionID int64) string {
	return fmt.Sprintf("%s@v%d", claimKey, versionID)
}

// NormalizeLogicalID 校验并规范化文献逻辑标识。
// 格式：<学科前缀>-<数字>，如 CHEM-1024；学科前缀取自白名单。
func NormalizeLogicalID(logicalID, discipline string) (string, error) {
	id := strings.TrimSpace(logicalID)
	if id == "" {
		return "", ErrEmptyLogicalID
	}
	prefix, num, ok := strings.Cut(id, "-")
	if !ok || prefix == "" {
		return "", ErrInvalid("逻辑标识必须形如 <学科前缀>-<编号>")
	}
	prefix = strings.ToUpper(prefix)
	if !strings.EqualFold(prefix, discipline) {
		return "", ErrCrossDiscipline
	}
	return prefix + "-" + strings.TrimSpace(num), nil
}

// DisciplinePrefix 返回学科的规范化前缀。
func DisciplinePrefix(d string) string {
	return strings.ToUpper(strings.TrimSpace(d))
}

// ValidDiscipline 校验学科名。
func ValidDiscipline(d string) bool {
	d = strings.TrimSpace(d)
	return len(d) >= 2 && len(d) <= 32
}
