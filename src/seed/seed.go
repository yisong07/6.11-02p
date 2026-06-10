package seed

import (
	"fmt"
	"time"

	"shortvideo-script-api/src/database"
	"shortvideo-script-api/src/models"
)

func Initialize() error {
	if err := seedScriptParagraphs(); err != nil {
		return err
	}
	if err := seedStoryboardCards(); err != nil {
		return err
	}
	if err := seedScenes(); err != nil {
		return err
	}
	if err := seedPropLists(); err != nil {
		return err
	}
	if err := seedActorSchedules(); err != nil {
		return err
	}
	if err := seedDeliveryClips(); err != nil {
		return err
	}
	if err := seedReshootRequests(); err != nil {
		return err
	}
	if err := seedShortVideoRecords(); err != nil {
		return err
	}
	if err := seedRuleConfigs(); err != nil {
		return err
	}
	return nil
}

func seedScriptParagraphs() error {
	items := []models.ScriptParagraph{
		{Code: "SP-001", Name: "产品介绍开场白", Status: models.StatusCompleted, Responsible: "张策划", Deadline: time.Now().AddDate(0, 0, -5), SourceChannel: "抖音官方", RiskLevel: models.RiskLevelLow},
		{Code: "SP-002", Name: "功能演示核心段落", Status: models.StatusProcessing, Responsible: "李导演助理", Deadline: time.Now().AddDate(0, 0, 3), SourceChannel: "内部策划", RiskLevel: models.RiskLevelMedium},
		{Code: "SP-003", Name: "用户评价展示", Status: models.StatusPending, Responsible: "王统筹", Deadline: time.Now().AddDate(0, 0, 7), SourceChannel: "小红书合作", RiskLevel: models.RiskLevelHigh},
		{Code: "SP-004", Name: "结尾引导转化", Status: models.StatusReviewing, Responsible: "赵审核", Deadline: time.Now().AddDate(0, 0, 10), SourceChannel: "抖音官方", RiskLevel: models.RiskLevelLow},
		{Code: "SP-005", Name: "品牌故事讲述", Status: models.StatusArchived, Responsible: "钱策划", Deadline: time.Now().AddDate(0, 0, -15), SourceChannel: "内部策划", RiskLevel: models.RiskLevelLow},
		{Code: "SP-006", Name: "异常测试段落", Status: models.StatusRejected, Responsible: "孙导演助理", Deadline: time.Now().AddDate(0, 0, -2), SourceChannel: "快手合作", RiskLevel: models.RiskLevelCritical},
	}

	for _, item := range items {
		query := `INSERT INTO script_paragraphs (code, name, status, responsible, deadline, source_channel, risk_level, created_at, updated_at) 
		          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
		now := time.Now()
		_, err := database.DB.Exec(query, item.Code, item.Name, item.Status, item.Responsible, item.Deadline, item.SourceChannel, item.RiskLevel, now, now)
		if err != nil {
			return fmt.Errorf("failed to seed script paragraph %s: %w", item.Code, err)
		}
	}
	return nil
}

func seedStoryboardCards() error {
	items := []models.StoryboardCard{
		{Code: "SBC-001", Name: "开场白分镜卡-镜头1", Status: models.StatusCompleted, Responsible: "张策划", SourceChannel: "抖音官方", RiskLevel: models.RiskLevelLow, Conclusion: "已完成拍摄"},
		{Code: "SBC-002", Name: "开场白分镜卡-镜头2", Status: models.StatusCompleted, Responsible: "张策划", SourceChannel: "抖音官方", RiskLevel: models.RiskLevelLow, Conclusion: "已完成拍摄"},
		{Code: "SBC-003", Name: "功能演示分镜卡-主镜头", Status: models.StatusProcessing, Responsible: "李导演助理", SourceChannel: "内部策划", RiskLevel: models.RiskLevelMedium, Conclusion: ""},
		{Code: "SBC-004", Name: "功能演示分镜卡-特写镜头", Status: models.StatusPending, Responsible: "李导演助理", SourceChannel: "内部策划", RiskLevel: models.RiskLevelHigh, Conclusion: ""},
		{Code: "SBC-005", Name: "用户评价分镜卡-场景A", Status: models.StatusPending, Responsible: "王统筹", SourceChannel: "小红书合作", RiskLevel: models.RiskLevelHigh, Conclusion: ""},
		{Code: "SBC-006", Name: "结尾引导分镜卡", Status: models.StatusReviewing, Responsible: "赵审核", SourceChannel: "抖音官方", RiskLevel: models.RiskLevelLow, Conclusion: "待复核"},
		{Code: "SBC-007", Name: "品牌故事分镜卡-历史镜头", Status: models.StatusArchived, Responsible: "钱策划", SourceChannel: "内部策划", RiskLevel: models.RiskLevelLow, Conclusion: "已归档"},
	}

	for _, item := range items {
		query := `INSERT INTO storyboard_cards (code, name, status, responsible, source_channel, risk_level, conclusion, created_at, updated_at) 
		          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
		now := time.Now()
		_, err := database.DB.Exec(query, item.Code, item.Name, item.Status, item.Responsible, item.SourceChannel, item.RiskLevel, item.Conclusion, now, now)
		if err != nil {
			return fmt.Errorf("failed to seed storyboard card %s: %w", item.Code, err)
		}
	}
	return nil
}

func seedScenes() error {
	items := []models.Scene{
		{Code: "SC-001", Name: "产品展示场次-上午", Status: models.StatusCompleted, Responsible: "李导演助理", RiskLevel: models.RiskLevelLow, Conclusion: "拍摄完成", ReviewNote: "光线良好"},
		{Code: "SC-002", Name: "产品展示场次-下午", Status: models.StatusProcessing, Responsible: "李导演助理", RiskLevel: models.RiskLevelMedium, Conclusion: "", ReviewNote: ""},
		{Code: "SC-003", Name: "用户访谈场次", Status: models.StatusPending, Responsible: "王统筹", RiskLevel: models.RiskLevelHigh, Conclusion: "", ReviewNote: ""},
		{Code: "SC-004", Name: "品牌展示场次", Status: models.StatusReviewing, Responsible: "赵审核", RiskLevel: models.RiskLevelLow, Conclusion: "待复核", ReviewNote: "需要补充道具"},
		{Code: "SC-005", Name: "异常测试场次", Status: models.StatusRejected, Responsible: "孙导演助理", RiskLevel: models.RiskLevelCritical, Conclusion: "档期冲突", ReviewNote: "演员档期冲突需重新安排"},
	}

	for _, item := range items {
		query := `INSERT INTO scenes (code, name, status, responsible, risk_level, conclusion, review_note, created_at, updated_at) 
		          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
		now := time.Now()
		_, err := database.DB.Exec(query, item.Code, item.Name, item.Status, item.Responsible, item.RiskLevel, item.Conclusion, item.ReviewNote, now, now)
		if err != nil {
			return fmt.Errorf("failed to seed scene %s: %w", item.Code, err)
		}
	}
	return nil
}

func seedPropLists() error {
	items := []models.PropList{
		{Code: "PL-001", Name: "产品道具清单", Status: models.StatusCompleted, Responsible: "王统筹", Conclusion: "道具齐全", ReviewNote: "已验收", Version: 2},
		{Code: "PL-002", Name: "场景布置道具", Status: models.StatusProcessing, Responsible: "王统筹", Conclusion: "", ReviewNote: "", Version: 1},
		{Code: "PL-003", Name: "服装道具清单", Status: models.StatusPending, Responsible: "孙导演助理", Conclusion: "", ReviewNote: "", Version: 1},
		{Code: "PL-004", Name: "灯光设备清单", Status: models.StatusReviewing, Responsible: "赵审核", Conclusion: "待复核", ReviewNote: "缺少备用灯", Version: 3},
		{Code: "PL-005", Name: "异常道具清单", Status: models.StatusRejected, Responsible: "王统筹", Conclusion: "道具缺失", ReviewNote: "关键道具未到位", Version: 1},
	}

	for _, item := range items {
		query := `INSERT INTO prop_lists (code, name, status, responsible, conclusion, review_note, version, created_at, updated_at) 
		          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
		now := time.Now()
		_, err := database.DB.Exec(query, item.Code, item.Name, item.Status, item.Responsible, item.Conclusion, item.ReviewNote, item.Version, now, now)
		if err != nil {
			return fmt.Errorf("failed to seed prop list %s: %w", item.Code, err)
		}
	}
	return nil
}

func seedActorSchedules() error {
	items := []models.ActorSchedule{
		{Code: "AS-001", Name: "主演档期安排", Status: models.StatusCompleted, Responsible: "孙导演助理", ReviewNote: "档期确认", Version: 2, Amount: 5000},
		{Code: "AS-002", Name: "配角档期安排", Status: models.StatusProcessing, Responsible: "孙导演助理", ReviewNote: "", Version: 1, Amount: 2000},
		{Code: "AS-003", Name: "嘉宾档期安排", Status: models.StatusPending, Responsible: "王统筹", ReviewNote: "", Version: 1, Amount: 3000},
		{Code: "AS-004", Name: "模特档期安排", Status: models.StatusReviewing, Responsible: "赵审核", ReviewNote: "档期冲突", Version: 3, Amount: 4000},
		{Code: "AS-005", Name: "异常档期安排", Status: models.StatusRejected, Responsible: "孙导演助理", ReviewNote: "档期冲突无法协调", Version: 1, Amount: 0},
	}

	for _, item := range items {
		query := `INSERT INTO actor_schedules (code, name, status, responsible, review_note, version, amount, created_at, updated_at) 
		          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
		now := time.Now()
		_, err := database.DB.Exec(query, item.Code, item.Name, item.Status, item.Responsible, item.ReviewNote, item.Version, item.Amount, now, now)
		if err != nil {
			return fmt.Errorf("failed to seed actor schedule %s: %w", item.Code, err)
		}
	}
	return nil
}

func seedDeliveryClips() error {
	items := []models.DeliveryClip{
		{Code: "DC-001", Name: "开场白交付片段", Status: models.StatusCompleted, Responsible: "张策划", Version: 2, Amount: 1000, Evidence: "交付凭证-001"},
		{Code: "DC-002", Name: "功能演示交付片段", Status: models.StatusProcessing, Responsible: "李导演助理", Version: 1, Amount: 2000, Evidence: ""},
		{Code: "DC-003", Name: "用户评价交付片段", Status: models.StatusPending, Responsible: "王统筹", Version: 1, Amount: 1500, Evidence: ""},
		{Code: "DC-004", Name: "结尾引导交付片段", Status: models.StatusReviewing, Responsible: "赵审核", Version: 1, Amount: 500, Evidence: "待验收"},
		{Code: "DC-005", Name: "品牌故事交付片段", Status: models.StatusArchived, Responsible: "钱策划", Version: 3, Amount: 3000, Evidence: "已归档凭证"},
	}

	for _, item := range items {
		query := `INSERT INTO delivery_clips (code, name, status, responsible, version, amount, evidence, created_at, updated_at) 
		          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
		now := time.Now()
		_, err := database.DB.Exec(query, item.Code, item.Name, item.Status, item.Responsible, item.Version, item.Amount, item.Evidence, now, now)
		if err != nil {
			return fmt.Errorf("failed to seed delivery clip %s: %w", item.Code, err)
		}
	}
	return nil
}

func seedReshootRequests() error {
	items := []models.ReshootRequest{
		{Code: "RR-001", Name: "开场白补拍请求", Status: models.StatusCompleted, Responsible: "张策划", Amount: 500, Evidence: "补拍凭证-001"},
		{Code: "RR-002", Name: "功能演示补拍请求", Status: models.StatusProcessing, Responsible: "李导演助理", Amount: 1000, Evidence: ""},
		{Code: "RR-003", Name: "用户评价补拍请求", Status: models.StatusPending, Responsible: "王统筹", Amount: 800, Evidence: ""},
		{Code: "RR-004", Name: "异常补拍请求", Status: models.StatusRejected, Responsible: "孙导演助理", Amount: 2000, Evidence: "档期冲突"},
	}

	for _, item := range items {
		query := `INSERT INTO reshoot_requests (code, name, status, responsible, amount, evidence, created_at, updated_at) 
		          VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
		now := time.Now()
		_, err := database.DB.Exec(query, item.Code, item.Name, item.Status, item.Responsible, item.Amount, item.Evidence, now, now)
		if err != nil {
			return fmt.Errorf("failed to seed reshoot request %s: %w", item.Code, err)
		}
	}
	return nil
}

func seedShortVideoRecords() error {
	items := []models.ShortVideoRecord{
		{Code: "SVR-001", Name: "产品介绍短视频", Status: models.StatusCompleted, Responsible: "张策划", Evidence: "视频凭证-001"},
		{Code: "SVR-002", Name: "功能演示短视频", Status: models.StatusProcessing, Responsible: "李导演助理", Evidence: ""},
		{Code: "SVR-003", Name: "用户评价短视频", Status: models.StatusPending, Responsible: "王统筹", Evidence: ""},
		{Code: "SVR-004", Name: "品牌故事短视频", Status: models.StatusArchived, Responsible: "钱策划", Evidence: "已归档"},
	}

	for _, item := range items {
		query := `INSERT INTO short_video_records (code, name, status, responsible, evidence, created_at, updated_at) 
		          VALUES (?, ?, ?, ?, ?, ?, ?)`
		now := time.Now()
		_, err := database.DB.Exec(query, item.Code, item.Name, item.Status, item.Responsible, item.Evidence, now, now)
		if err != nil {
			return fmt.Errorf("failed to seed short video record %s: %w", item.Code, err)
		}
	}
	return nil
}

func seedRuleConfigs() error {
	items := []models.RuleConfig{
		{RuleName: "script_paragraph", RuleType: "weight", Weight: 0.25, Threshold: 0.0, Version: 1, Active: true},
		{RuleName: "storyboard_card", RuleType: "weight", Weight: 0.25, Threshold: 0.0, Version: 1, Active: true},
		{RuleName: "scene", RuleType: "weight", Weight: 0.20, Threshold: 0.0, Version: 1, Active: true},
		{RuleName: "prop_list", RuleType: "weight", Weight: 0.15, Threshold: 0.0, Version: 1, Active: true},
		{RuleName: "anomaly", RuleType: "weight", Weight: 0.15, Threshold: 0.0, Version: 1, Active: true},
		{RuleName: "prop_anomaly_threshold", RuleType: "threshold", Weight: 1.0, Threshold: 0.3, Version: 1, Active: true},
		{RuleName: "actor_conflict_threshold", RuleType: "threshold", Weight: 1.0, Threshold: 0.2, Version: 1, Active: true},
		{RuleName: "priority_threshold", RuleType: "threshold", Weight: 1.0, Threshold: 0.5, Version: 1, Active: true},
	}

	for _, item := range items {
		query := `INSERT INTO rule_configs (rule_name, rule_type, weight, threshold, version, active, start_time, end_time, created_at, updated_at) 
		          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
		now := time.Now()
		_, err := database.DB.Exec(query, item.RuleName, item.RuleType, item.Weight, item.Threshold, item.Version, item.Active, nil, nil, now, now)
		if err != nil {
			return fmt.Errorf("failed to seed rule config %s: %w", item.RuleName, err)
		}
	}
	return nil
}