package notice

import (
	"fmt"
	"time"

	"task176-citeprop/internal/model"
	"task176-citeprop/internal/store"
)

// DigestService 生成订阅摘要：某订阅者关注的学科下，
// 已发布通告的影响数量汇总。
type DigestService struct {
	st *store.Store
}

// NewDigestService 创建摘要服务。
func NewDigestService(st *store.Store) *DigestService { return &DigestService{st: st} }

// CreateSubscription 创建订阅。
func (d *DigestService) CreateSubscription(subscriber, discipline string) (*model.Subscription, error) {
	if subscriber == "" {
		return nil, model.ErrInvalid("订阅者不能为空")
	}
	if discipline == "" {
		return nil, model.ErrInvalid("学科不能为空")
	}
	sub := &model.Subscription{
		Subscriber: subscriber,
		Discipline: discipline,
		CreatedAt:  time.Now(),
	}
	id, err := d.st.InsertSubscription(sub)
	if err != nil {
		return nil, err
	}
	sub.ID = id
	return sub, nil
}

// BuildDigest 为订阅生成一份摘要：汇总该学科下所有已发布通告。
func (d *DigestService) BuildDigest(subscriptionID int64) (*model.Digest, error) {
	target, err := d.st.GetSubscription(subscriptionID)
	if err != nil {
		return nil, err
	}
	if target == nil {
		return nil, model.ErrNotFound("订阅")
	}
	summary, err := d.summarizeDiscipline(target.Discipline)
	if err != nil {
		return nil, err
	}
	dig := &model.Digest{
		SubscriptionID: subscriptionID,
		Summary:        summary,
		CreatedAt:      time.Now(),
	}
	// 关联最近一份已发布通告（摘要锚点）。
	if latest, err := d.latestPublishedNotice(); err == nil && latest != nil {
		dig.NoticeID = latest.ID
	}
	id, err := d.st.InsertDigest(dig)
	if err != nil {
		return nil, err
	}
	dig.ID = id
	return dig, nil
}

// summarizeDiscipline 汇总某学科下已发布通告的影响数量。
func (d *DigestService) summarizeDiscipline(discipline string) (string, error) {
	corrections, err := d.st.ListCorrections(1000, 0)
	if err != nil {
		return "", err
	}
	severe := 0
	notices := 0
	for _, c := range corrections {
		latest, err := d.st.LatestNotice(c.ID)
		if err != nil || latest == nil || latest.Status != model.NPublished {
			continue
		}
		notices++
		if snap, err := SnapshotOf(latest); err == nil {
			severe += countSevere(snap)
		}
	}
	return fmt.Sprintf("学科 %s：已发布通告 %d 份，结论级影响合计 %d 项", discipline, notices, severe), nil
}

// countSevere 统计快照中结论级影响（待复核/复现确认）。
func countSevere(s *NoticeSnapshot) int {
	n := 0
	for _, e := range s.Impacts {
		if e.Level == string(model.LPendingReview) || e.Level == string(model.LConfirmReproduction) {
			n++
		}
	}
	return n
}

// latestPublishedNotice 返回最近一份已发布通告（摘要锚点）。
func (d *DigestService) latestPublishedNotice() (*model.ImpactNotice, error) {
	corrections, err := d.st.ListCorrections(1000, 0)
	if err != nil {
		return nil, err
	}
	for i := len(corrections) - 1; i >= 0; i-- {
		latest, err := d.st.LatestNotice(corrections[i].ID)
		if err == nil && latest != nil && latest.Status == model.NPublished {
			return latest, nil
		}
	}
	return nil, nil
}

// Digests 列出某订阅的摘要。
func (d *DigestService) Digests(subscriptionID int64) ([]*model.Digest, error) {
	return d.st.GetDigestsBySubscription(subscriptionID)
}
