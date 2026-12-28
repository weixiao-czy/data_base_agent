package planning

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/weixiao-czy/data_base_agent/internal/prompts"
)

type Option struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type Question struct {
	Body    string   `json:"body"`
	Options []Option `json:"options"`
	Warning string   `json:"warning,omitempty"`
}

var (
	marker     = regexp.MustCompile(`^[\[【]\s*(复述|说明|问题|选项|要求|注意)\s*[\]】]\s*[：:]?\s*`)
	optionLine = regexp.MustCompile(`^([a-zA-Z]|\d{1,2})\s*[.、．)）]\s*(\S.*)$`)
	hint       = regexp.MustCompile(`^[（(].*(输入|可选|也可以|直接)`)
)

func parseQuestion(text string) Question {
	var body []string
	var q Question
	for raw := range strings.SplitSeq(text, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "\x60\x60\x60") {
			continue
		}
		line = marker.ReplaceAllString(strings.ReplaceAll(line, "**", ""), "")
		if line == "" || hint.MatchString(line) {
			continue
		}
		if m := optionLine.FindStringSubmatch(line); m != nil {
			// The prompt allows 2–4 choices. Reject oversized answers before
			// the desktop schedules speculative requests for each option.
			if len(q.Options) >= 4 {
				return Question{}
			}
			for _, opt := range q.Options {
				if strings.EqualFold(opt.Key, m[1]) {
					return Question{}
				}
			}
			q.Options = append(q.Options, Option{m[1], m[2]})
			continue
		}
		body = append(body, line)
	}
	q.Body = strings.Join(body, "\n")
	return q
}

func historyText(history []Entry) string {
	lines := make([]string, len(history))
	for i, e := range history {
		lines[i] = e.Role + ": " + e.Content
	}
	return strings.Join(lines, "\n")
}

func fallback(err error) string {
	if err == nil {
		return "模型回复格式不完整，已使用本地规则。"
	}
	return err.Error() + "，已使用本地规则。"
}

func (c *Client) Restate(ctx context.Context, topic string) Question {
	prompt := "\n\n---\n\n用户输入：「" + topic + "」\n请输出复述和选项："
	answer, err := c.Chat(ctx, prompts.Restate, prompt)
	q := parseQuestion(answer)
	if err != nil || q.Body == "" || len(q.Options) < 2 {
		q = ruleRestate(topic)
		q.Warning = fallback(err)
	}
	if !strings.HasSuffix(q.Body, "？") && !strings.HasSuffix(q.Body, "?") {
		q.Body += "\n\n你更接近哪个方向？"
	}
	for i := range q.Options {
		q.Options[i].Key = strconv.Itoa(i + 1)
	}
	return q
}

// Probe uses 1-based rounds. Only the last three turns go to the model;
// local de-duplication still considers the full conversation.
func (c *Client) Probe(ctx context.Context, interpretation string, history []Entry, round, maxRounds int) Question {
	round = max(1, round)
	if round > maxRounds {
		return Question{Warning: "已达到澄清轮次上限，请生成需求翻译卡。"}
	}
	recent := history[max(0, len(history)-6):]
	prompt := fmt.Sprintf("\n\n---\n\n当前理解：%s\n当前轮次：第 %d 轮\n剩余机会：%d 轮\n对话历史：\n%s\n\n请输出追问问题：", interpretation, round, maxRounds-round, historyText(recent))
	answer, err := c.Chat(ctx, prompts.Probe, prompt)
	q := parseQuestion(answer)
	if err != nil || q.Body == "" || len(q.Options) < 2 {
		q = ruleProbe(interpretation, history, round)
		q.Warning = fallback(err)
	}
	return q
}

func containsAny(text string, terms ...string) bool {
	for _, term := range terms {
		if strings.Contains(text, term) {
			return true
		}
	}
	return false
}

func ruleRestate(topic string) Question {
	prefix := "围绕「" + topic + "」的"
	labels := []string{prefix + "理论研究", prefix + "应用实践", prefix + "系统实现"}
	switch {
	case containsAny(topic, "多头注意力", "multi-head attention"):
		labels = []string{prefix + "机制原理与理论分析（数学推导、参数作用、与单头注意力的对比）", prefix + "模型训练与效率", prefix + "应用实践"}
	case containsAny(topic, "大模型", "LLM") && containsAny(topic, "检索", "文献"):
		labels = []string{"大模型在文献检索中的应用（交互设计方向）", "大模型在文献检索中的应用（算法优化方向）", "大模型在文献检索中的应用（效果评估方向）"}
	case containsAny(topic, "文献检索", "论文检索"):
		labels = []string{"文献检索系统的用户体验优化", "文献检索算法的改进", "文献检索效果的评估方法"}
	}
	q := Question{Body: "我理解你关注的是「" + topic + "」相关的问题。"}
	for _, label := range labels {
		q.Options = append(q.Options, Option{Label: label})
	}
	return q
}

type fork struct{ body, a, b, c string }

func (f fork) question() Question {
	return Question{Body: f.body, Options: []Option{{"A", f.a}, {"B", f.b}, {"C", f.c}}}
}

var dimensions = []fork{
	{"你想从哪个角度切入这个研究？", "理论分析", "实验验证", "系统实现"},
	{"你希望在什么样的具体场景下验证你的想法？", "真实用户/数据集", "公开基准测试", "实验室原型"},
	{"你更倾向沿用成熟方法，还是探索新方法？", "沿用并改进现有方法", "组合多种方法", "提出全新思路"},
	{"你目前手上有可用的数据或工具吗？", "有数据", "有工具/平台", "都还没有"},
	{"你打算用什么标准判断做得好不好？", "量化指标", "用户研究", "案例分析"},
	{"最终你希望产出什么？", "论文", "可运行系统", "调研报告"},
	{"这个研究的时间尺度大概是？", "一学期内", "一年左右", "长期项目"},
	{"这个方向上你已经读过哪些工作？", "只了解大概", "读过几篇", "比较熟悉"},
	{"你更愿意做稳妥的增量工作，还是高风险高回报的探索？", "稳妥增量", "高风险探索", "两者结合"},
	{"有什么是你明确不想做的？", "不想做工程实现", "不想做理论推导", "暂时没有"},
}

func ruleProbe(interpretation string, history []Entry, round int) Question {
	if round == 1 {
		switch {
		case containsAny(interpretation, "交互", "设计"):
			return fork{"你更关心具体的交互设计方案，还是用户体验评估方法？", "交互设计方案", "用户体验评估", "都关心"}.question()
		case containsAny(interpretation, "算法", "检索"):
			return fork{"你更关注检索算法的改进，还是检索效果的评估？", "检索算法改进", "检索效果评估", "都关注"}.question()
		}
	}
	idx := min(round-1, len(dimensions)-1)
	for offset := range dimensions {
		f := dimensions[(idx+offset)%len(dimensions)]
		asked := false
		for _, e := range history {
			if e.Role == "agent" && strings.Contains(e.Content, f.body) {
				asked = true
				break
			}
		}
		if !asked {
			return f.question()
		}
	}
	return dimensions[idx].question()
}
