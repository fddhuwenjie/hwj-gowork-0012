package domain

import (
	"errors"
	"fmt"
	"sort"
)

// 评分范围常量
const (
	MinScore = 0.0
	MaxScore = 100.0
)

// 场次状态
type SessionStatus string

const (
	SessionActive SessionStatus = "active"
	SessionEnded  SessionStatus = "ended"
)

// Sample 表示登记的茶叶样品
type Sample struct {
	ID          string `json:"id"`
	RealCode    string `json:"real_code"`   // 真实编号（对外隐藏）
	Name        string `json:"name"`        // 名称或描述
	Description string `json:"description"` // 额外描述
}

// Session 表示一次审评场次
type Session struct {
	ID     string        `json:"id"`
	Status SessionStatus `json:"status"`
}

// BlindAssignment 表示某个场次中样品与盲码的映射
type BlindAssignment struct {
	SampleID  string `json:"sample_id"`
	SessionID string `json:"session_id"`
	BlindCode string `json:"blind_code"`
}

// Score 表示某评委对某盲码的评分
type Score struct {
	BlindCode string  `json:"blind_code"`
	JudgeID   string  `json:"judge_id"`
	Score     float64 `json:"score"`
}

// SampleResult 用于汇总结果展示
type SampleResult struct {
	BlindCode  string  `json:"blind_code"`
	RealCode   string  `json:"real_code,omitempty"` // 仅在结束后返回
	Name       string  `json:"name,omitempty"`
	AvgScore   float64 `json:"avg_score,omitempty"`
	ScoreCount int     `json:"score_count"`
}

// ValidateScore 检查评分是否在允许区间内（包含边界 0 和 100）
func ValidateScore(score float64) error {
	if score < MinScore || score > MaxScore {
		return fmt.Errorf("评分必须在 %v ~ %v 之间", MinScore, MaxScore)
	}
	return nil
}

// SortResults 按平均分降序、平均分相同时按盲码升序排序
// 接受指针切片，原地排序
func SortResults(results []*SampleResult) {
	sort.SliceStable(results, func(i, j int) bool {
		if results[i].AvgScore != results[j].AvgScore {
			return results[i].AvgScore > results[j].AvgScore // 降序
		}
		return results[i].BlindCode < results[j].BlindCode // 升序
	})
}

// 常见错误
var (
	ErrNotFound             = errors.New("资源不存在")
	ErrAlreadyExists        = errors.New("资源已存在")
	ErrSessionEnded         = errors.New("场次已结束")
	ErrSessionNotEnded      = errors.New("场次尚未结束")
	ErrDuplicateScore       = errors.New("该评委已对该盲码评过分")
	ErrInvalidScore         = errors.New("评分超出允许范围")
	ErrBlindCodeNotAssigned = errors.New("盲码未分配给该场次")
)
