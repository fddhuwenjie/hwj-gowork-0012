package service

import (
	"testing"

	"blindreview/internal/domain"
	"blindreview/internal/store"
)

func setupService(t *testing.T) *Service {
	s := store.NewMemoryStore()
	svc := NewService(s)
	// 登记样品
	_, err := svc.RegisterSample("s1", "REAL-001", "龙井", "绿茶")
	if err != nil {
		t.Fatalf("登记样品失败: %v", err)
	}
	_, err = svc.RegisterSample("s2", "REAL-002", "碧螺春", "绿茶")
	if err != nil {
		t.Fatalf("登记样品失败: %v", err)
	}
	_, err = svc.RegisterSample("s3", "REAL-003", "铁观音", "乌龙茶")
	if err != nil {
		t.Fatalf("登记样品失败: %v", err)
	}
	// 创建场次
	_, err = svc.CreateSession("session1")
	if err != nil {
		t.Fatalf("创建场次失败: %v", err)
	}
	// 生成盲码
	_, err = svc.GenerateBlindCodes("session1")
	if err != nil {
		t.Fatalf("生成盲码失败: %v", err)
	}
	return svc
}

func TestBlindCodeIsolation(t *testing.T) {
	svc := setupService(t)
	// 未结束前获取样品列表，不应包含真实编号
	results, err := svc.GetSessionSamples("session1")
	if err != nil {
		t.Fatalf("获取样品列表失败: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("期望3个样品，得到 %d", len(results))
	}
	for _, r := range results {
		if r.RealCode != "" {
			t.Errorf("未结束场次泄漏真实编号: %+v", r)
		}
		if r.BlindCode == "" {
			t.Error("盲码不应为空")
		}
	}

	// 结束场次
	if err := svc.EndSession("session1"); err != nil {
		t.Fatalf("结束场次失败: %v", err)
	}

	// 结束后获取样品列表，应包含真实编号
	results, err = svc.GetSessionSamples("session1")
	if err != nil {
		t.Fatalf("获取样品列表失败: %v", err)
	}
	for _, r := range results {
		if r.RealCode == "" {
			t.Errorf("结束后应返回真实编号: %+v", r)
		}
	}
}

func TestDuplicateScoreRejected(t *testing.T) {
	svc := setupService(t)
	// 获取一个盲码
	assignments, _ := svc.store.ListBlindAssignments("session1")
	if len(assignments) == 0 {
		t.Fatal("无盲码可用")
	}
	blindCode := assignments[0].BlindCode
	judge := "judge1"

	// 第一次评分应成功
	err := svc.SubmitScore("session1", blindCode, judge, 85.5)
	if err != nil {
		t.Fatalf("第一次评分失败: %v", err)
	}
	// 第二次评分应返回重复错误
	err = svc.SubmitScore("session1", blindCode, judge, 90.0)
	if err != domain.ErrDuplicateScore {
		t.Fatalf("期望 ErrDuplicateScore，得到 %v", err)
	}
}

func TestJudgeCanScoreDifferentBlindCodes(t *testing.T) {
	svc := setupService(t)
	assignments, err := svc.store.ListBlindAssignments("session1")
	if err != nil || len(assignments) < 2 {
		t.Fatalf("need at least two blind codes: %v", err)
	}
	if err := svc.SubmitScore("session1", assignments[0].BlindCode, "judge-shared", 82); err != nil {
		t.Fatalf("first score failed: %v", err)
	}
	if err := svc.SubmitScore("session1", assignments[1].BlindCode, "judge-shared", 88); err != nil {
		t.Fatalf("same judge should be able to score another blind code: %v", err)
	}
}

func TestScoreRangeValidation(t *testing.T) {
	svc := setupService(t)
	assignments, _ := svc.store.ListBlindAssignments("session1")
	blindCode := assignments[0].BlindCode
	judge := "judge2"

	// 低于最小值
	err := svc.SubmitScore("session1", blindCode, judge, -1)
	if err != domain.ErrInvalidScore {
		t.Fatalf("期望 ErrInvalidScore，得到 %v", err)
	}
	// 高于最大值
	err = svc.SubmitScore("session1", blindCode, judge, 101)
	if err != domain.ErrInvalidScore {
		t.Fatalf("期望 ErrInvalidScore，得到 %v", err)
	}
	// 边界值应成功
	err = svc.SubmitScore("session1", blindCode, judge, 0)
	if err != nil {
		t.Fatalf("边界值 0 应成功，得到 %v", err)
	}
	err = svc.SubmitScore("session1", blindCode, "judge3", 100)
	if err != nil {
		t.Fatalf("边界值 100 应成功，得到 %v", err)
	}
}

func TestSessionEndBoundary(t *testing.T) {
	svc := setupService(t)
	// 结束场次
	if err := svc.EndSession("session1"); err != nil {
		t.Fatalf("结束场次失败: %v", err)
	}
	// 结束后再提交评分应失败
	assignments, _ := svc.store.ListBlindAssignments("session1")
	blindCode := assignments[0].BlindCode
	err := svc.SubmitScore("session1", blindCode, "judge4", 80)
	if err != domain.ErrSessionEnded {
		t.Fatalf("期望 ErrSessionEnded，得到 %v", err)
	}
	// 再次结束应返回已结束错误
	err = svc.EndSession("session1")
	if err != domain.ErrSessionEnded {
		t.Fatalf("期望 ErrSessionEnded，得到 %v", err)
	}
	// 结束后获取结果应成功
	_, err = svc.GetSessionResults("session1")
	if err != nil {
		t.Fatalf("获取结果失败: %v", err)
	}
	// 未结束的场次获取结果应失败
	svc2 := setupService(t)
	_, err = svc2.GetSessionResults("session1")
	if err != domain.ErrSessionNotEnded {
		t.Fatalf("期望 ErrSessionNotEnded，得到 %v", err)
	}
}

func TestResultsSorting(t *testing.T) {
	svc := setupService(t)
	// 获取所有盲码
	assignments, _ := svc.store.ListBlindAssignments("session1")
	if len(assignments) != 3 {
		t.Fatalf("期望3个盲码，得到 %d", len(assignments))
	}
	// 为三个盲码分别评分，构造不同平均分
	blind1 := assignments[0].BlindCode
	blind2 := assignments[1].BlindCode
	blind3 := assignments[2].BlindCode

	// 盲码1: 两个评分，平均分 90
	svc.SubmitScore("session1", blind1, "j1", 90)
	svc.SubmitScore("session1", blind1, "j2", 90)
	// 盲码2: 一个评分，平均分 85
	svc.SubmitScore("session1", blind2, "j1", 85)
	// 盲码3: 三个评分，平均分 80
	svc.SubmitScore("session1", blind3, "j1", 80)
	svc.SubmitScore("session1", blind3, "j2", 80)
	svc.SubmitScore("session1", blind3, "j3", 80)

	// 结束场次
	svc.EndSession("session1")

	results, err := svc.GetSessionResults("session1")
	if err != nil {
		t.Fatalf("获取结果失败: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("期望3个结果，得到 %d", len(results))
	}
	// 期望顺序：盲码1(90) > 盲码2(85) > 盲码3(80)
	if results[0].BlindCode != blind1 {
		t.Errorf("排序错误，第一个应为 %s, 得到 %s", blind1, results[0].BlindCode)
	}
	if results[1].BlindCode != blind2 {
		t.Errorf("排序错误，第二个应为 %s, 得到 %s", blind2, results[1].BlindCode)
	}
	if results[2].BlindCode != blind3 {
		t.Errorf("排序错误，第三个应为 %s, 得到 %s", blind3, results[2].BlindCode)
	}

	// 测试平均分相同按盲码升序
	// 重新构造：使得两个盲码平均分相同
	svc2 := setupService(t)
	assignments2, _ := svc2.store.ListBlindAssignments("session1")
	b1 := assignments2[0].BlindCode
	b2 := assignments2[1].BlindCode
	// 给 b1 和 b2 相同的平均分
	svc2.SubmitScore("session1", b1, "j1", 70)
	svc2.SubmitScore("session1", b2, "j1", 70)
	svc2.EndSession("session1")
	results2, _ := svc2.GetSessionResults("session1")
	// 找到这两个盲码的位置，检查顺序
	var idxB1, idxB2 int
	for i, r := range results2 {
		if r.BlindCode == b1 {
			idxB1 = i
		}
		if r.BlindCode == b2 {
			idxB2 = i
		}
	}
	if b1 < b2 {
		if idxB1 > idxB2 {
			t.Errorf("平均分相同时应按盲码升序，%s 应在 %s 之前", b1, b2)
		}
	} else {
		if idxB2 > idxB1 {
			t.Errorf("平均分相同时应按盲码升序，%s 应在 %s 之前", b2, b1)
		}
	}
}
