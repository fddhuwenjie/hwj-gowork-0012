package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"blindreview/internal/domain"
	"blindreview/internal/store"
)

// Service 封装业务逻辑
type Service struct {
	store *store.MemoryStore
}

// NewService 创建服务实例
func NewService(s *store.MemoryStore) *Service {
	return &Service{store: s}
}

// RegisterSample 登记样品
func (s *Service) RegisterSample(id, realCode, name, description string) (*domain.Sample, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(realCode) == "" {
		return nil, fmt.Errorf("样品ID和真实编号不能为空")
	}
	sample := &domain.Sample{
		ID:          id,
		RealCode:    realCode,
		Name:        name,
		Description: description,
	}
	if err := s.store.SaveSample(sample); err != nil {
		return nil, err
	}
	return sample, nil
}

// CreateSession 创建审评场次
func (s *Service) CreateSession(id string) (*domain.Session, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("场次ID不能为空")
	}
	session := &domain.Session{
		ID:     id,
		Status: domain.SessionActive,
	}
	if err := s.store.SaveSession(session); err != nil {
		return nil, err
	}
	return session, nil
}

// GenerateBlindCodes 为场次中尚未分配盲码的样品生成盲码
// 可以多次调用，只会为未分配的样品生成新盲码
// 返回本次生成的盲码分配列表
func (s *Service) GenerateBlindCodes(sessionID string) ([]*domain.BlindAssignment, error) {
	session, err := s.store.GetSession(sessionID)
	if err != nil {
		return nil, err
	}
	if session.Status == domain.SessionEnded {
		return nil, domain.ErrSessionEnded
	}

	// 获取所有样品
	// 注意：MemoryStore 没有直接列出所有样品的方法，我们需要通过其他方式获取
	// 为简化，我们在 Service 中维护一个样品ID列表？但内存存储设计上未提供列出方法。
	// 修改方案：给 MemoryStore 增加 ListSamples 方法，但为避免改动太多，这里直接使用存储内部已有的 samples map 遍历
	// 由于 Service 直接持有了 MemoryStore 具体类型，可以访问其字段吗？不应该直接访问。
	// 为了保持封装，我们为 MemoryStore 增加 ListSampleIDs 方法
	// 这里添加方法到 store 中
	// 但为了不增加复杂度，直接在 service 中通过 store 的 GetSample 遍历所有可能ID？不现实。
	// 因此还是需要在 store 层提供列出所有样品ID的方法，我们修改 MemoryStore 添加 ListSampleIDs。
	// 注意：store.MemoryStore 是我们自己的类型，可以调用其方法。
	// 由于当前代码还未写 ListSampleIDs，我们可以在 service 中通过类型断言？不，我们直接假设 store 有 ListSampleIDs 方法，稍后补充。
	// 临时方案：Service 中存储一份样品ID列表，但并发下不一致。
	// 最佳：在 store 中添加 ListSampleIDs。
	// 调整：我们在生成 files 时，需要在 store/memory.go 中补充 ListSampleIDs 方法。
	// 为避免现在遗漏，这里先调用 store.ListSampleIDs()，并确保内存存储实现了它。
	sampleIDs, err := s.store.ListSampleIDs()
	if err != nil {
		return nil, err
	}

	assignments, err := s.store.ListBlindAssignments(sessionID)
	if err != nil {
		return nil, err
	}
	assignedSampleIDs := make(map[string]bool)
	usedBlindCodes := make(map[string]bool)
	for _, ass := range assignments {
		assignedSampleIDs[ass.SampleID] = true
		usedBlindCodes[ass.BlindCode] = true
	}

	newAssignments := []*domain.BlindAssignment{}
	for _, sampleID := range sampleIDs {
		if assignedSampleIDs[sampleID] {
			continue
		}
		// 生成一个唯一盲码
		blindCode, err := generateUniqueBlindCode(usedBlindCodes)
		if err != nil {
			return nil, err
		}
		assignment := &domain.BlindAssignment{
			SampleID:  sampleID,
			SessionID: sessionID,
			BlindCode: blindCode,
		}
		if err := s.store.AddBlindAssignment(assignment); err != nil {
			return nil, err
		}
		newAssignments = append(newAssignments, assignment)
		usedBlindCodes[blindCode] = true
	}
	return newAssignments, nil
}

// generateUniqueBlindCode 生成一个随机的、不在 used 集合中的 6 位大写字母数字码
func generateUniqueBlindCode(used map[string]bool) (string, error) {
	for {
		b := make([]byte, 3) // 3 bytes = 6 hex chars
		if _, err := rand.Read(b); err != nil {
			return "", err
		}
		code := strings.ToUpper(hex.EncodeToString(b))
		if !used[code] {
			return code, nil
		}
	}
}

// GetSessionSamples 获取场次样品列表
// 若场次未结束，只返回盲码和名称，不返回真实编号
// 若场次已结束，额外返回真实编号
func (s *Service) GetSessionSamples(sessionID string) ([]*domain.SampleResult, error) {
	session, err := s.store.GetSession(sessionID)
	if err != nil {
		return nil, err
	}
	assignments, err := s.store.ListBlindAssignments(sessionID)
	if err != nil {
		return nil, err
	}
	results := make([]*domain.SampleResult, 0, len(assignments))
	for _, ass := range assignments {
		sample, err := s.store.GetSample(ass.SampleID)
		if err != nil {
			return nil, err
		}
		res := &domain.SampleResult{
			BlindCode: ass.BlindCode,
			Name:      sample.Name,
		}
		// 仅在场次结束后才揭示真实编号，避免进行中提前泄漏
		if session.Status == domain.SessionEnded {
			res.RealCode = sample.RealCode
		}
		results = append(results, res)
	}
	return results, nil
}

// SubmitScore 提交评分
func (s *Service) SubmitScore(sessionID, blindCode, judgeID string, score float64) error {
	session, err := s.store.GetSession(sessionID)
	if err != nil {
		return err
	}
	if session.Status == domain.SessionEnded {
		return domain.ErrSessionEnded
	}
	// 验证盲码属于该场次
	_, err = s.store.GetBlindAssignment(sessionID, blindCode)
	if err != nil {
		return domain.ErrBlindCodeNotAssigned
	}
	// 验证评分区间
	if err := domain.ValidateScore(score); err != nil {
		return domain.ErrInvalidScore
	}
	// 保存评分，处理重复
	scoreRec := &domain.Score{
		BlindCode: blindCode,
		JudgeID:   judgeID,
		Score:     score,
	}
	if err := s.store.SaveScore(sessionID, scoreRec); err != nil {
		return err
	}
	return nil
}

// EndSession 结束场次
func (s *Service) EndSession(sessionID string) error {
	session, err := s.store.GetSession(sessionID)
	if err != nil {
		return err
	}
	if session.Status == domain.SessionEnded {
		return domain.ErrSessionEnded
	}
	return s.store.UpdateSessionStatus(sessionID, domain.SessionEnded)
}

// GetSessionResults 获取结束后汇总结果
func (s *Service) GetSessionResults(sessionID string) ([]*domain.SampleResult, error) {
	session, err := s.store.GetSession(sessionID)
	if err != nil {
		return nil, err
	}
	if session.Status != domain.SessionEnded {
		return nil, domain.ErrSessionNotEnded
	}
	assignments, err := s.store.ListBlindAssignments(sessionID)
	if err != nil {
		return nil, err
	}
	scores, err := s.store.ListScores(sessionID)
	if err != nil {
		return nil, err
	}
	// 按盲码聚合评分
	scoreMap := make(map[string][]float64)
	for _, sc := range scores {
		scoreMap[sc.BlindCode] = append(scoreMap[sc.BlindCode], sc.Score)
	}

	results := make([]*domain.SampleResult, 0, len(assignments))
	for _, ass := range assignments {
		sample, err := s.store.GetSample(ass.SampleID)
		if err != nil {
			return nil, err
		}
		scoresForBlind := scoreMap[ass.BlindCode]
		avg := 0.0
		if len(scoresForBlind) > 0 {
			sum := 0.0
			for _, v := range scoresForBlind {
				sum += v
			}
			avg = sum / float64(len(scoresForBlind))
		}
		res := &domain.SampleResult{
			BlindCode:  ass.BlindCode,
			RealCode:   sample.RealCode,
			Name:       sample.Name,
			AvgScore:   avg,
			ScoreCount: len(scoresForBlind),
		}
		results = append(results, res)
	}
	// 排序：平均分降序，相同按盲码升序
	domain.SortResults(results)
	return results, nil
}
