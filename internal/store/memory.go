package store

import (
	"fmt"
	"sync"

	"blindreview/internal/domain"
)

// MemoryStore 实现基于内存的存储，带读写锁保证并发安全
type MemoryStore struct {
	mu            sync.RWMutex
	samples       map[string]*domain.Sample
	sessions      map[string]*domain.Session
	assignments   map[string]map[string]*domain.BlindAssignment // sessionID -> blindCode -> assignment
	blindToSample map[string]map[string]string                  // sessionID -> blindCode -> sampleID (快速查找)
	scores        map[string]map[string]*domain.Score           // sessionID -> key(judgeID:blindCode) -> score
}

// NewMemoryStore 创建新的内存存储
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		samples:       make(map[string]*domain.Sample),
		sessions:      make(map[string]*domain.Session),
		assignments:   make(map[string]map[string]*domain.BlindAssignment),
		blindToSample: make(map[string]map[string]string),
		scores:        make(map[string]map[string]*domain.Score),
	}
}

// SaveSample 保存样品，若 ID 已存在则返回错误
func (s *MemoryStore) SaveSample(sample *domain.Sample) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.samples[sample.ID]; exists {
		return domain.ErrAlreadyExists
	}
	s.samples[sample.ID] = sample
	return nil
}

// GetSample 根据 ID 获取样品
func (s *MemoryStore) GetSample(id string) (*domain.Sample, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sample, ok := s.samples[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	// 返回拷贝避免外部修改
	copySample := *sample
	return &copySample, nil
}

// SaveSession 保存场次
func (s *MemoryStore) SaveSession(session *domain.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.sessions[session.ID]; exists {
		return domain.ErrAlreadyExists
	}
	s.sessions[session.ID] = session
	s.assignments[session.ID] = make(map[string]*domain.BlindAssignment)
	s.blindToSample[session.ID] = make(map[string]string)
	s.scores[session.ID] = make(map[string]*domain.Score)
	return nil
}

// GetSession 获取场次
func (s *MemoryStore) GetSession(id string) (*domain.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copySession := *session
	return &copySession, nil
}

// UpdateSessionStatus 更新场次状态
func (s *MemoryStore) UpdateSessionStatus(id string, status domain.SessionStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[id]
	if !ok {
		return domain.ErrNotFound
	}
	session.Status = status
	return nil
}

// AddBlindAssignment 为场次中的样品分配盲码，若盲码已存在则返回错误
func (s *MemoryStore) AddBlindAssignment(assignment *domain.BlindAssignment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 检查场次是否存在
	if _, ok := s.sessions[assignment.SessionID]; !ok {
		return domain.ErrNotFound
	}
	// 检查样品是否存在
	if _, ok := s.samples[assignment.SampleID]; !ok {
		return domain.ErrNotFound
	}
	// 检查盲码是否已被使用
	sessionBlinds := s.assignments[assignment.SessionID]
	if sessionBlinds == nil {
		return fmt.Errorf("场次未初始化")
	}
	if _, exists := sessionBlinds[assignment.BlindCode]; exists {
		return domain.ErrAlreadyExists
	}
	// 检查该样品是否已分配过盲码（一个样品在一个场次只能有一个盲码）
	for _, existing := range sessionBlinds {
		if existing.SampleID == assignment.SampleID {
			return domain.ErrAlreadyExists
		}
	}
	sessionBlinds[assignment.BlindCode] = assignment
	s.blindToSample[assignment.SessionID][assignment.BlindCode] = assignment.SampleID
	return nil
}

// GetBlindAssignment 获取场次中某盲码的分配信息
func (s *MemoryStore) GetBlindAssignment(sessionID, blindCode string) (*domain.BlindAssignment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sessionBlinds, ok := s.assignments[sessionID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	assignment, ok := sessionBlinds[blindCode]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copyAss := *assignment
	return &copyAss, nil
}

// ListBlindAssignments 获取场次所有盲码分配
func (s *MemoryStore) ListBlindAssignments(sessionID string) ([]*domain.BlindAssignment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sessionBlinds, ok := s.assignments[sessionID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	result := make([]*domain.BlindAssignment, 0, len(sessionBlinds))
	for _, ass := range sessionBlinds {
		copyAss := *ass
		result = append(result, &copyAss)
	}
	return result, nil
}

// SaveScore 保存评分，若同一评委同一盲码已存在则返回错误
func (s *MemoryStore) SaveScore(sessionID string, score *domain.Score) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	sessionScores, ok := s.scores[sessionID]
	if !ok {
		return domain.ErrNotFound
	}
	key := score.JudgeID + ":" + score.BlindCode
	if _, exists := sessionScores[key]; exists {
		return domain.ErrDuplicateScore
	}
	sessionScores[key] = score
	return nil
}

// ListScores 获取场次所有评分
func (s *MemoryStore) ListScores(sessionID string) ([]*domain.Score, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sessionScores, ok := s.scores[sessionID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	result := make([]*domain.Score, 0, len(sessionScores))
	for _, sc := range sessionScores {
		copySc := *sc
		result = append(result, &copySc)
	}
	return result, nil
}

// ListSampleIDs 返回所有已登记样品的 ID 列表
func (s *MemoryStore) ListSampleIDs() ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.samples))
	for id := range s.samples {
		ids = append(ids, id)
	}
	return ids, nil
}
