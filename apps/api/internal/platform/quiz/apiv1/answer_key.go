package apiv1

import (
	"encoding/json"
	"errors"
)

type storedSingle struct {
	Options []string `json:"options"`
	Answer  int      `json:"answer"`
}

type storedMultiple struct {
	Options []string `json:"options"`
	Answers []int    `json:"answers"`
}

type storedJudge struct {
	Answer bool `json:"answer"`
}

type submitSingle struct {
	Value *int `json:"value"`
}

type submitMultiple struct {
	Values []int `json:"values"`
}

type submitJudge struct {
	Value *bool `json:"value"`
}

func parseChoices(qtype string, raw json.RawMessage) ([]string, error) {
	switch qtype {
	case quizTypeSingle:
		var c storedSingle
		if err := json.Unmarshal(raw, &c); err != nil {
			return nil, err
		}
		if c.Options == nil {
			c.Options = []string{}
		}
		return c.Options, nil
	case quizTypeMultiple:
		var c storedMultiple
		if err := json.Unmarshal(raw, &c); err != nil {
			return nil, err
		}
		if c.Options == nil {
			c.Options = []string{}
		}
		return c.Options, nil
	default:
		return []string{}, nil
	}
}

func parseKey(qtype string, raw json.RawMessage) (indexes []int, judge *bool, err error) {
	switch qtype {
	case quizTypeSingle:
		var c storedSingle
		if err := json.Unmarshal(raw, &c); err != nil {
			return nil, nil, err
		}
		return []int{c.Answer}, nil, nil
	case quizTypeMultiple:
		var c storedMultiple
		if err := json.Unmarshal(raw, &c); err != nil {
			return nil, nil, err
		}
		if c.Answers == nil {
			c.Answers = []int{}
		}
		return c.Answers, nil, nil
	case quizTypeJudge:
		var c storedJudge
		if err := json.Unmarshal(raw, &c); err != nil {
			return nil, nil, err
		}
		v := c.Answer
		return []int{}, &v, nil
	default:
		return []int{}, nil, nil
	}
}

func encodeContent(qtype string, choices []string, indexes []int, judge *bool) (json.RawMessage, error) {
	switch qtype {
	case quizTypeSingle:
		ans := 0
		if len(indexes) > 0 {
			ans = indexes[0]
		}
		return json.Marshal(storedSingle{Options: choices, Answer: ans})
	case quizTypeMultiple:
		if indexes == nil {
			indexes = []int{}
		}
		return json.Marshal(storedMultiple{Options: choices, Answers: indexes})
	case quizTypeJudge:
		v := false
		if judge != nil {
			v = *judge
		}
		return json.Marshal(storedJudge{Answer: v})
	default:
		return json.RawMessage("{}"), nil
	}
}

func encodeSubmission(qtype string, sub QuizSubmission) (json.RawMessage, error) {
	switch qtype {
	case quizTypeSingle:
		v := 0
		if len(sub.ChoiceIndexes) > 0 {
			v = int(sub.ChoiceIndexes[0])
		}
		return json.Marshal(submitSingle{Value: &v})
	case quizTypeMultiple:
		return json.Marshal(submitMultiple{Values: toInts(sub.ChoiceIndexes)})
	case quizTypeJudge:
		v := false
		if sub.JudgeChoice != nil {
			v = *sub.JudgeChoice
		}
		return json.Marshal(submitJudge{Value: &v})
	default:
		return json.RawMessage("{}"), nil
	}
}

func decodeSubmission(qtype string, raw json.RawMessage) (QuizSubmission, error) {
	out := QuizSubmission{ChoiceIndexes: []ChoiceIndex{}}
	if len(raw) == 0 {
		return out, nil
	}
	switch qtype {
	case quizTypeSingle:
		var s submitSingle
		if err := json.Unmarshal(raw, &s); err != nil {
			return out, err
		}
		if s.Value != nil {
			out.ChoiceIndexes = []ChoiceIndex{ChoiceIndex(*s.Value)}
		}
	case quizTypeMultiple:
		var s submitMultiple
		if err := json.Unmarshal(raw, &s); err != nil {
			return out, err
		}
		out.ChoiceIndexes = toIndexes(s.Values)
	case quizTypeJudge:
		var s submitJudge
		if err := json.Unmarshal(raw, &s); err != nil {
			return out, err
		}
		out.JudgeChoice = s.Value
	}
	return out, nil
}

func grade(qtype string, content, submitted json.RawMessage) (bool, error) {
	switch qtype {
	case quizTypeSingle:
		var c storedSingle
		var s submitSingle
		if err := json.Unmarshal(content, &c); err != nil {
			return false, err
		}
		if err := json.Unmarshal(submitted, &s); err != nil {
			return false, err
		}
		return s.Value != nil && *s.Value == c.Answer, nil
	case quizTypeMultiple:
		var c storedMultiple
		var s submitMultiple
		if err := json.Unmarshal(content, &c); err != nil {
			return false, err
		}
		if err := json.Unmarshal(submitted, &s); err != nil {
			return false, err
		}
		return intSetEqual(c.Answers, s.Values), nil
	case quizTypeJudge:
		var c storedJudge
		var s submitJudge
		if err := json.Unmarshal(content, &c); err != nil {
			return false, err
		}
		if err := json.Unmarshal(submitted, &s); err != nil {
			return false, err
		}
		return s.Value != nil && *s.Value == c.Answer, nil
	default:
		return false, errors.New("unknown quiz type")
	}
}

func intSetEqual(a, b []int) bool {
	set := make(map[int]struct{}, len(a))
	for _, v := range a {
		set[v] = struct{}{}
	}
	seen := make(map[int]struct{}, len(b))
	for _, v := range b {
		if _, ok := set[v]; !ok {
			return false
		}
		seen[v] = struct{}{}
	}
	return len(seen) == len(set)
}
