package service

import "strings"

type TaskTypeResult struct {
	DetectedTaskType            string `json:"detected_task_type"`
	Complexity                  string `json:"complexity"`
	RecommendedNodeGranularity  string `json:"recommended_node_granularity"`
	TemplateName                string `json:"template_name"`
	Reason                      string `json:"reason"`
	RecommendedDisplayMode      string `json:"recommended_display_mode"`
	RecommendedDeliveryType     string `json:"recommended_delivery_type"`
	RecommendedAgentCtrlStyle   string `json:"recommended_agent_control_style"`
}

var codingKeywords = []string{
	"开发", "写代码", "项目", "web", "app", "后端", "前端", "api", "数据库",
	"页面", "vibe coding", "生成代码", "修复代码", "代码", "编程", "接口",
	"服务器", "部署", "docker", "微服务", "全栈", "管理系统", "todo",
	"crud", "restful", "gin", "vue", "react", "node", "python", "java",
	"golang", "typescript", "javascript",
}

var imageKeywords = []string{
	"生图", "生成图片", "图片", "海报", "插画", "封面", "文生图",
	"图像生成", "画", "绘图", "illustration", "image", "poster",
	"logo", "图标", "banner", "背景图", "素材",
}

var videoKeywords = []string{
	"视频", "生成视频", "分镜", "脚本", "画面", "配音", "剪辑",
	"文生视频", "动画", "短片", "影片", "video", "storyboard",
}

var documentKeywords = []string{
	"文档", "报告", "readme", "说明书", "markdown", "总结", "论文",
	"方案", "文档生成", "写文档", "document", "report", "md",
	"技术文档", "需求文档", "设计文档",
}

var simpleIndicators = []string{
	"简单", "小工具", "脚本", "demo", "示例", "单文件", "一个函数",
	"一个脚本", "快速", "简单脚本", "小脚本", "命令行", "计算器",
	"排序算法", "简单计算器", "一个简单", "simple", "script", "tool",
	"小demo", "小程序", "hello world", "单个",
}

var complexIndicators = []string{
	"完整", "系统", "平台", "工作台", "数据库", "登录", "权限",
	"多角色", "多页面", "多接口", "文件上传", "地图", "支付",
	"队列", "第三方", "部署", "docker", "微服务", "全栈",
	"前后端", "用户系统", "管理后台", "电商平台", "完整项目",
	"完整系统", "多模块", "集成", "注册", "认证", "鉴权",
	"redis", "mysql", "postgres", "mongodb", "消息队列",
	"websocket", "ssr", "kubernetes", "k8s", "ci/cd",
	"工作流平台", "管理系统",
}

var mediumIndicators = []string{
	"多文件", "2-4", "简单前端", "简单后端", "api", "测试",
	"文档", "待办", "博客", "个人", "订阅", "提醒", "统计",
	"小项目", "简单web", "简单应用", "管理", "增删改查",
	"列表", "表单", "简单管理",
}

func DetectTaskType(prompt string) TaskTypeResult {
	lower := strings.ToLower(prompt)

	taskType := detectTaskCategory(lower)
	complexity := detectComplexity(lower, taskType)
	granularity := complexityToGranularity(complexity)
	templateName := taskType + "_" + complexity
	reason := buildReason(taskType, complexity, prompt)

	deliveryType := taskTypeToDeliveryType(taskType)

	return TaskTypeResult{
		DetectedTaskType:           taskType,
		Complexity:                 complexity,
		RecommendedNodeGranularity: granularity,
		TemplateName:               templateName,
		Reason:                     reason,
		RecommendedDisplayMode:     "status_overview",
		RecommendedDeliveryType:    deliveryType,
		RecommendedAgentCtrlStyle:  "telemetry",
	}
}

func detectTaskCategory(lower string) string {
	codingScore := countMatches(lower, codingKeywords)
	imageScore := countMatches(lower, imageKeywords)
	videoScore := countMatches(lower, videoKeywords)
	documentScore := countMatches(lower, documentKeywords)

	scores := map[string]int{
		"coding":   codingScore,
		"image":    imageScore,
		"video":    videoScore,
		"document": documentScore,
	}

	maxScore := 0
	maxType := "coding"
	for t, s := range scores {
		if s > maxScore {
			maxScore = s
			maxType = t
		}
	}

	nonZero := 0
	for _, s := range scores {
		if s > 0 {
			nonZero++
		}
	}

	if nonZero > 1 && maxScore > 0 {
		secondMax := 0
		for t, s := range scores {
			if t != maxType && s > secondMax {
				secondMax = s
			}
		}
		if secondMax > 0 && maxScore-secondMax <= 1 {
			return "mixed"
		}
	}

	switch maxType {
	case "image":
		return "media_image"
	case "video":
		return "media_video"
	case "document":
		return "document"
	default:
		if maxScore == 0 {
			return "unknown"
		}
		return "coding"
	}
}

func detectComplexity(lower string, taskType string) string {
	simpleScore := countMatches(lower, simpleIndicators)
	complexScore := countMatches(lower, complexIndicators)
	mediumScore := countMatches(lower, mediumIndicators)

	if simpleScore > 0 && simpleScore >= complexScore && simpleScore >= mediumScore {
		return "simple"
	}
	if complexScore > 0 && complexScore > simpleScore {
		return "complex"
	}
	if mediumScore > 0 && mediumScore > simpleScore {
		return "medium"
	}

	if simpleScore > 0 && complexScore == 0 && mediumScore == 0 {
		return "simple"
	}
	if complexScore > 0 && simpleScore == 0 {
		return "complex"
	}

	wordCount := len(strings.Fields(lower))
	if wordCount <= 10 && simpleScore >= complexScore {
		return "simple"
	}
	if complexScore >= 2 {
		return "complex"
	}
	if mediumScore >= 1 {
		return "medium"
	}

	if taskType == "media_image" || taskType == "document" {
		return "simple"
	}

	return "medium"
}

func complexityToGranularity(complexity string) string {
	switch complexity {
	case "simple":
		return "compact"
	case "medium":
		return "standard"
	case "complex":
		return "detailed"
	default:
		return "standard"
	}
}

func taskTypeToDeliveryType(taskType string) string {
	switch taskType {
	case "coding":
		return "code_project"
	case "media_image":
		return "image_result"
	case "media_video":
		return "video_result"
	case "document":
		return "document_result"
	case "mixed":
		return "mixed"
	default:
		return "code_project"
	}
}

func buildReason(taskType, complexity, prompt string) string {
	taskLabel := map[string]string{
		"coding":      "代码开发",
		"media_image":  "图片生成",
		"media_video":  "视频生成",
		"document":    "文档生成",
		"mixed":       "混合任务",
		"unknown":     "未知任务",
	}

	complexityLabel := map[string]string{
		"simple":  "简单",
		"medium":  "中等",
		"complex": "复杂",
	}

	tl := taskLabel[taskType]
	if tl == "" {
		tl = "未知任务"
	}
	cl := complexityLabel[complexity]
	if cl == "" {
		cl = "中等"
	}

	reasons := []string{}
	reasons = append(reasons, "任务类型："+tl)
	reasons = append(reasons, "复杂度："+cl)

	lower := strings.ToLower(prompt)
	if countMatches(lower, simpleIndicators) > 0 {
		reasons = append(reasons, "用户明确表示简单需求")
	}
	if countMatches(lower, complexIndicators) > 0 {
		reasons = append(reasons, "包含复杂系统特征关键词")
	}

	return strings.Join(reasons, "；")
}

func countMatches(text string, keywords []string) int {
	count := 0
	for _, kw := range keywords {
		if strings.Contains(text, kw) {
			count++
		}
	}
	return count
}
