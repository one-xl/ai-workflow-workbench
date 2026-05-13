package repository

import (
	"ai-workflow-workbench/backend/internal/model"

	"gorm.io/gorm"
)

func seedTemplates(db *gorm.DB) error {
	var count int64
	db.Model(&model.WorkflowTemplate{}).Count(&count)
	if count > 0 {
		return nil
	}

	for _, t := range builtInTemplates() {
		if err := db.Create(&t.Template).Error; err != nil {
			return err
		}
		tid := t.Template.ID
		for i := range t.Nodes {
			t.Nodes[i].TemplateID = tid
			if err := db.Create(&t.Nodes[i]).Error; err != nil {
				return err
			}
		}
		for i := range t.Edges {
			t.Edges[i].TemplateID = tid
			if err := db.Create(&t.Edges[i]).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

type templateBundle struct {
	Template model.WorkflowTemplate
	Nodes    []model.TemplateNode
	Edges    []model.TemplateEdge
}

func builtInTemplates() []templateBundle {
	return []templateBundle{
		aiVideoTemplate(),
		aiImageTemplate(),
		vibeCodingTemplate(),
		apiTestTemplate(),
		graduationTemplate(),
	}
}

func aiVideoTemplate() templateBundle {
	return templateBundle{
		Template: model.WorkflowTemplate{
			Slug: "ai-video", Title: "AI 视频生成工作流", Category: "创意内容",
			Description: "从选题策划到分镜脚本、画面提示词、配音文案，一站式完成 AI 短视频制作流程。",
			Icon: "🎬", Difficulty: "intermediate", Tags: "视频,AI,创意", IsBuiltIn: true,
		},
		Nodes: []model.TemplateNode{
			{TempID: "v1", Title: "选题与目标定位", NodeType: "planning", Level: 1, OrderIndex: 1, Prompt: "根据用户输入的视频主题，确定目标受众、平台定位（抖音/B站/YouTube）、视频风格和预期时长。", DemoOutput: "## 选题定位\n- 主题：AI 工具效率提升\n- 目标受众：科技爱好者\n- 平台：B站\n- 风格：科普讲解+实操演示\n- 时长：3-5分钟", EstimatedTokens: 1500},
			{TempID: "v2", Title: "脚本大纲编写", NodeType: "content", Level: 1, OrderIndex: 2, Prompt: "根据选题定位，编写视频脚本大纲，包括开场、核心段落、结尾，每段标注时长和要点。", DemoOutput: "## 脚本大纲\n1. 开场 (0:00-0:30)：AI 工具的爆发式增长\n2. 工具介绍 (0:30-2:00)：5款必备工具\n3. 实操演示 (2:00-4:00)：实际案例\n4. 总结 (4:00-4:30)：效率对比", EstimatedTokens: 2000},
			{TempID: "v3", Title: "分镜脚本设计", NodeType: "design", Level: 1, OrderIndex: 3, Prompt: "将脚本大纲细化为分镜脚本，每个分镜包含画面描述、旁白文案、动作指令和时长。", DemoOutput: "## 分镜脚本\n| 镜号 | 画面 | 旁白 | 时长 |\n|------|------|------|------|\n| 1 | 科技感开场动画 | 你有没有发现... | 5s |\n| 2 | 屏幕录制展示 | 第一款工具是... | 20s |", EstimatedTokens: 3000},
			{TempID: "v4", Title: "AI 画面提示词生成", NodeType: "generation", Level: 1, OrderIndex: 4, Prompt: "为每个分镜生成 AI 绘图提示词（适配 Midjourney/Stable Diffusion），包含风格、构图、光线描述。", DemoOutput: "## 画面提示词\n**镜1**: futuristic tech intro, neon blue particles, dark background, cinematic lighting, 4k, --ar 16:9\n**镜2**: screen recording mockup, clean UI, soft ambient light", EstimatedTokens: 2500},
			{TempID: "v5", Title: "配音文案与节奏标注", NodeType: "content", Level: 1, OrderIndex: 5, Prompt: "整理最终配音文案，标注语速、停顿、重音和背景音乐切换点。", DemoOutput: "## 配音文案\n[BGM: 轻快科技风]\n**（正常语速）** 在过去一年里，AI 工具经历了爆发式增长...\n**（加重）** 但真正能提升效率的，只有这五款。\n[停顿 1s]", EstimatedTokens: 2000},
			{TempID: "v6", Title: "成品审查与优化建议", NodeType: "review", Level: 1, OrderIndex: 6, Prompt: "审查全部产出物，检查脚本连贯性、提示词质量、文案节奏，给出优化建议。", DemoOutput: "## 审查结果\n✅ 脚本结构完整\n✅ 提示词风格统一\n⚠️ 建议：镜3的旁白可再精简\n⚠️ 建议：增加一个数据对比画面", EstimatedTokens: 1500},
		},
		Edges: []model.TemplateEdge{
			{SourceTempID: "v1", TargetTempID: "v2", EdgeType: "dependency"},
			{SourceTempID: "v2", TargetTempID: "v3", EdgeType: "dependency"},
			{SourceTempID: "v3", TargetTempID: "v4", EdgeType: "dependency"},
			{SourceTempID: "v3", TargetTempID: "v5", EdgeType: "dependency"},
			{SourceTempID: "v4", TargetTempID: "v6", EdgeType: "dependency"},
			{SourceTempID: "v5", TargetTempID: "v6", EdgeType: "dependency"},
		},
	}
}

func aiImageTemplate() templateBundle {
	return templateBundle{
		Template: model.WorkflowTemplate{
			Slug: "ai-image", Title: "AI 图片生成工作流", Category: "创意内容",
			Description: "从风格定义到提示词工程，系统化生成高质量 AI 图片，支持批量变体。",
			Icon: "🎨", Difficulty: "beginner", Tags: "图片,提示词,AI绘画", IsBuiltIn: true,
		},
		Nodes: []model.TemplateNode{
			{TempID: "i1", Title: "风格与主题定义", NodeType: "planning", Level: 1, OrderIndex: 1, Prompt: "确定图片风格（写实/插画/赛博朋克等）、主题、用途和目标分辨率。", DemoOutput: "## 风格定义\n- 风格：赛博朋克 × 新中式\n- 主题：未来城市中的传统建筑\n- 用途：社交媒体封面\n- 分辨率：1920×1080", EstimatedTokens: 1200},
			{TempID: "i2", Title: "主体与构图设计", NodeType: "design", Level: 1, OrderIndex: 2, Prompt: "设计画面主体元素、构图方式（三分法/对称/黄金分割）和视角。", DemoOutput: "## 构图设计\n- 主体：古典亭台楼阁 + 霓虹灯\n- 构图：三分法，建筑偏右\n- 视角：低角度仰拍\n- 前景：雨水反射", EstimatedTokens: 1500},
			{TempID: "i3", Title: "正向提示词生成", NodeType: "generation", Level: 1, OrderIndex: 3, Prompt: "生成完整的 AI 绘画正向提示词，包含主体描述、风格修饰、光线、细节和质量标签。", DemoOutput: "ancient Chinese pavilion with neon lights, cyberpunk city background, rain reflections, low angle shot, volumetric lighting, highly detailed, 8k, masterpiece, best quality, cinematic composition", EstimatedTokens: 1500},
			{TempID: "i4", Title: "负面提示词生成", NodeType: "generation", Level: 1, OrderIndex: 4, Prompt: "生成负面提示词，排除常见缺陷（变形、模糊、水印等）。", DemoOutput: "lowres, bad anatomy, bad hands, text, error, missing fingers, extra digit, fewer digits, cropped, worst quality, low quality, watermark, blurry, deformed", EstimatedTokens: 800},
			{TempID: "i5", Title: "批量变体方案", NodeType: "generation", Level: 1, OrderIndex: 5, Prompt: "基于主提示词生成 3-5 个变体方案，调整风格、光线或构图参数。", DemoOutput: "## 变体方案\n1. 日落版本：golden hour lighting\n2. 雪景版本：snow covered, winter atmosphere\n3. 夜景版本：midnight, city lights bokeh", EstimatedTokens: 1200},
		},
		Edges: []model.TemplateEdge{
			{SourceTempID: "i1", TargetTempID: "i2", EdgeType: "dependency"},
			{SourceTempID: "i2", TargetTempID: "i3", EdgeType: "dependency"},
			{SourceTempID: "i2", TargetTempID: "i4", EdgeType: "dependency"},
			{SourceTempID: "i3", TargetTempID: "i5", EdgeType: "dependency"},
		},
	}
}

func vibeCodingTemplate() templateBundle {
	return templateBundle{
		Template: model.WorkflowTemplate{
			Slug: "vibe-coding", Title: "Vibe Coding 项目开发", Category: "软件开发",
			Description: "从需求分析到代码实现、测试部署，AI 辅助完成全栈项目开发。",
			Icon: "💻", Difficulty: "advanced", Tags: "开发,全栈,编程", IsBuiltIn: true,
		},
		Nodes: []model.TemplateNode{
			{TempID: "c1", Title: "需求分析与技术选型", NodeType: "planning", Level: 1, OrderIndex: 1, Prompt: "分析项目需求，确定技术栈（前端框架、后端语言、数据库）和架构模式。", DemoOutput: "## 技术选型\n- 前端：Vue 3 + Element Plus\n- 后端：Go + Gin + GORM\n- 数据库：SQLite（开发）/ PostgreSQL（生产）\n- 架构：前后端分离 + RESTful API", EstimatedTokens: 2000},
			{TempID: "c2", Title: "数据库设计", NodeType: "design", Level: 1, OrderIndex: 2, Prompt: "设计数据库表结构、字段定义、索引和关联关系。", DemoOutput: "## 数据表设计\n```sql\nCREATE TABLE users (\n  id INTEGER PRIMARY KEY,\n  username VARCHAR(80) UNIQUE,\n  password_hash TEXT,\n  created_at TIMESTAMP\n);\n```", EstimatedTokens: 2500},
			{TempID: "c3", Title: "API 接口设计", NodeType: "design", Level: 1, OrderIndex: 3, Prompt: "设计 RESTful API 接口，包括路径、方法、请求参数和响应格式。", DemoOutput: "## API 设计\n| 方法 | 路径 | 说明 |\n|------|------|------|\n| POST | /auth/register | 用户注册 |\n| POST | /auth/login | 用户登录 |\n| GET | /api/items | 列表查询 |", EstimatedTokens: 2500},
			{TempID: "c4", Title: "后端核心代码生成", NodeType: "code_generation", Level: 1, OrderIndex: 4, Prompt: "根据 API 设计和数据库表结构，生成后端核心代码（路由、Handler、Service、Model）。", DemoOutput: "```go\nfunc (h *Handler) ListItems(c *gin.Context) {\n    var items []model.Item\n    h.DB.Find(&items)\n    c.JSON(200, gin.H{\"data\": items})\n}\n```", EstimatedTokens: 4000},
			{TempID: "c5", Title: "前端页面开发", NodeType: "code_generation", Level: 1, OrderIndex: 5, Prompt: "根据 API 接口生成前端页面组件，包括列表页、表单页和详情页。", DemoOutput: "```vue\n<template>\n  <el-table :data=\"items\">\n    <el-table-column prop=\"name\" label=\"名称\" />\n  </el-table>\n</template>\n```", EstimatedTokens: 4000},
			{TempID: "c6", Title: "测试与部署方案", NodeType: "review", Level: 1, OrderIndex: 6, Prompt: "编写测试用例并给出部署方案（Docker 配置、环境变量、启动脚本）。", DemoOutput: "## 部署方案\n```dockerfile\nFROM golang:1.21-alpine AS builder\nWORKDIR /app\nCOPY . .\nRUN go build -o server ./cmd/server\n```", EstimatedTokens: 3000},
		},
		Edges: []model.TemplateEdge{
			{SourceTempID: "c1", TargetTempID: "c2", EdgeType: "dependency"},
			{SourceTempID: "c1", TargetTempID: "c3", EdgeType: "dependency"},
			{SourceTempID: "c2", TargetTempID: "c4", EdgeType: "dependency"},
			{SourceTempID: "c3", TargetTempID: "c4", EdgeType: "dependency"},
			{SourceTempID: "c3", TargetTempID: "c5", EdgeType: "dependency"},
			{SourceTempID: "c4", TargetTempID: "c6", EdgeType: "dependency"},
			{SourceTempID: "c5", TargetTempID: "c6", EdgeType: "dependency"},
		},
	}
}

func apiTestTemplate() templateBundle {
	return templateBundle{
		Template: model.WorkflowTemplate{
			Slug: "api-test", Title: "接口测试用例生成", Category: "质量保障",
			Description: "根据 API 文档自动生成覆盖正常、异常、边界和安全场景的测试用例。",
			Icon: "🧪", Difficulty: "intermediate", Tags: "测试,API,质量", IsBuiltIn: true,
		},
		Nodes: []model.TemplateNode{
			{TempID: "t1", Title: "接口文档解析", NodeType: "planning", Level: 1, OrderIndex: 1, Prompt: "解析用户提供的 API 文档，提取接口列表、参数定义和业务规则。", DemoOutput: "## 接口清单\n1. POST /users - 创建用户（必填: username, password）\n2. GET /users/:id - 查询用户\n3. PUT /users/:id - 更新用户\n4. DELETE /users/:id - 删除用户", EstimatedTokens: 2000},
			{TempID: "t2", Title: "正常场景用例", NodeType: "generation", Level: 1, OrderIndex: 2, Prompt: "为每个接口生成正常流程的测试用例，包含请求参数和预期响应。", DemoOutput: "## 正常场景\n### TC-001: 创建用户成功\n- 请求: POST /users {username: \"test\", password: \"123456\"}\n- 预期: 200, 返回用户ID", EstimatedTokens: 2500},
			{TempID: "t3", Title: "异常场景用例", NodeType: "generation", Level: 1, OrderIndex: 3, Prompt: "生成参数缺失、格式错误、权限不足等异常场景的测试用例。", DemoOutput: "## 异常场景\n### TC-010: 缺少必填字段\n- 请求: POST /users {}\n- 预期: 400, 错误信息包含 'username is required'", EstimatedTokens: 2500},
			{TempID: "t4", Title: "边界值用例", NodeType: "generation", Level: 1, OrderIndex: 4, Prompt: "生成边界值测试用例：空字符串、超长字符串、特殊字符、最大最小值等。", DemoOutput: "## 边界值\n### TC-020: 用户名超长\n- 请求: POST /users {username: \"a\"*256}\n- 预期: 400, 用户名长度限制提示", EstimatedTokens: 2000},
			{TempID: "t5", Title: "测试报告生成", NodeType: "review", Level: 1, OrderIndex: 5, Prompt: "汇总所有测试用例，生成结构化测试报告，统计覆盖率和风险点。", DemoOutput: "## 测试报告\n- 总用例数: 35\n- 正常场景: 12\n- 异常场景: 15\n- 边界值: 8\n- 覆盖率: 接口 100%, 参数 85%", EstimatedTokens: 1500},
		},
		Edges: []model.TemplateEdge{
			{SourceTempID: "t1", TargetTempID: "t2", EdgeType: "dependency"},
			{SourceTempID: "t1", TargetTempID: "t3", EdgeType: "dependency"},
			{SourceTempID: "t1", TargetTempID: "t4", EdgeType: "dependency"},
			{SourceTempID: "t2", TargetTempID: "t5", EdgeType: "dependency"},
			{SourceTempID: "t3", TargetTempID: "t5", EdgeType: "dependency"},
			{SourceTempID: "t4", TargetTempID: "t5", EdgeType: "dependency"},
		},
	}
}

func graduationTemplate() templateBundle {
	return templateBundle{
		Template: model.WorkflowTemplate{
			Slug: "graduation", Title: "毕业设计辅助工作流", Category: "学术研究",
			Description: "辅助完成毕业设计全流程：开题报告、技术方案、代码实现、论文撰写。",
			Icon: "🎓", Difficulty: "advanced", Tags: "毕设,论文,学术", IsBuiltIn: true,
		},
		Nodes: []model.TemplateNode{
			{TempID: "g1", Title: "选题与开题报告", NodeType: "planning", Level: 1, OrderIndex: 1, Prompt: "根据研究方向生成开题报告，包括研究背景、目的、意义、国内外现状和技术路线。", DemoOutput: "## 开题报告\n### 研究背景\n随着大语言模型的快速发展...\n### 研究目的\n设计一个基于 AI 的工作流管理系统...\n### 技术路线\nVue 3 + Go + SQLite", EstimatedTokens: 3000},
			{TempID: "g2", Title: "系统需求分析", NodeType: "planning", Level: 1, OrderIndex: 2, Prompt: "从功能需求和非功能需求两方面进行系统分析，绘制用例图描述。", DemoOutput: "## 功能需求\n1. 工作流创建与管理\n2. AI 自动拆解任务\n3. 节点执行与追踪\n## 非功能需求\n- 响应时间 < 2s\n- 支持并发用户", EstimatedTokens: 2500},
			{TempID: "g3", Title: "系统设计文档", NodeType: "design", Level: 1, OrderIndex: 3, Prompt: "编写系统设计文档，包括总体架构图、模块划分、数据库设计和接口设计。", DemoOutput: "## 系统架构\n采用 B/S 架构，前后端分离设计。\n### 模块划分\n1. 用户认证模块\n2. 工作流引擎模块\n3. AI 调度模块", EstimatedTokens: 3000},
			{TempID: "g4", Title: "核心功能实现", NodeType: "code_generation", Level: 1, OrderIndex: 4, Prompt: "实现系统核心模块的代码，包含关键算法说明和代码注释。", DemoOutput: "## 核心代码\n### 拓扑排序算法\n```go\nfunc TopologicalSort(nodes, edges) []Node {\n    // Kahn's algorithm\n}\n```", EstimatedTokens: 4000},
			{TempID: "g5", Title: "测试与结果分析", NodeType: "review", Level: 1, OrderIndex: 5, Prompt: "设计测试方案，执行功能测试和性能测试，分析测试结果。", DemoOutput: "## 测试结果\n| 测试项 | 结果 | 耗时 |\n|--------|------|------|\n| 用户注册 | 通过 | 120ms |\n| 工作流创建 | 通过 | 350ms |", EstimatedTokens: 2500},
			{TempID: "g6", Title: "论文撰写辅助", NodeType: "content", Level: 1, OrderIndex: 6, Prompt: "根据前述所有产出物，生成论文各章节的框架和关键段落草稿。", DemoOutput: "## 论文框架\n第1章 绪论\n第2章 相关技术\n第3章 系统需求分析\n第4章 系统设计\n第5章 系统实现\n第6章 测试与分析\n第7章 总结与展望", EstimatedTokens: 4000},
		},
		Edges: []model.TemplateEdge{
			{SourceTempID: "g1", TargetTempID: "g2", EdgeType: "dependency"},
			{SourceTempID: "g2", TargetTempID: "g3", EdgeType: "dependency"},
			{SourceTempID: "g3", TargetTempID: "g4", EdgeType: "dependency"},
			{SourceTempID: "g4", TargetTempID: "g5", EdgeType: "dependency"},
			{SourceTempID: "g5", TargetTempID: "g6", EdgeType: "dependency"},
		},
	}
}
