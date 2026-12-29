package apiv1

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/pkg/problem"
)

func tooShort(pointer string, min int) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonTooShort, "too short once surrounding whitespace is removed", &problem.FieldParams{MinLength: &min})
}

func tooMany(pointer string, max int) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonTooManyItems, "more items than the field allows", &problem.FieldParams{MaxItems: &max})
}

func tooFew(pointer string, min int) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonTooFewItems, "fewer items than the field allows", &problem.FieldParams{MinItems: &min})
}

func duplicateItem(pointer string) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonDuplicateItem, "duplicate of an earlier item", nil)
}

func immutable(pointer string) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonImmutable, "this field cannot be changed", nil)
}

func inconsistent(pointer, other string) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonInconsistentWith, other, nil)
}

func unknownRef(pointer string) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonUnknownReference, "the referenced work is not a visible catalog work", nil)
}

func outOfRange(pointer string, min, max float64) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonOutOfRange, "outside the allowed range", &problem.FieldParams{Minimum: &min, Maximum: &max})
}

func parseWorkIDs(raw []repr.DecimalID, pointer string) ([]int, []problem.FieldError) {
	if raw == nil {
		return nil, nil
	}
	if len(raw) > maxWorks {
		return nil, []problem.FieldError{tooMany(pointer, maxWorks)}
	}
	var errs []problem.FieldError
	out := make([]int, 0, len(raw))
	seen := map[int]int{}
	for i, part := range raw {
		ptr := pointer + "/" + strconv.Itoa(i)
		id, ok := repr.ParseID(repr.DecimalID(strings.TrimSpace(string(part))))
		if !ok {
			errs = append(errs, problem.AtPointer(ptr, problem.ReasonInvalidFormat, "must be a positive decimal integer", nil))
			continue
		}
		if prev, ok := seen[id]; ok {
			errs = append(errs, duplicateItem(ptr))
			_ = prev
			continue
		}
		seen[id] = i
		out = append(out, id)
	}
	return out, errs
}

func validateChoices(qtype string, raw []QuizChoice, required bool) ([]string, []problem.FieldError) {
	if raw == nil && !required {
		return nil, nil
	}
	if qtype == quizTypeJudge {
		if len(raw) > 0 {
			return nil, []problem.FieldError{inconsistent("/choices", "/quiz_type")}
		}
		return []string{}, nil
	}
	if len(raw) > maxChoices {
		return nil, []problem.FieldError{tooMany("/choices", maxChoices)}
	}
	if len(raw) < minChoices {
		return nil, []problem.FieldError{tooFew("/choices", minChoices)}
	}
	var errs []problem.FieldError
	out := make([]string, 0, len(raw))
	seen := map[string]int{}
	for i, c := range raw {
		ptr := "/choices/" + strconv.Itoa(i)
		if utf8.RuneCountInString(string(c)) > maxChoiceLen {
			errs = append(errs, httpapi.TooLong(ptr, maxChoiceLen))
			continue
		}
		name := trimSpace(string(c))
		if name == "" {
			errs = append(errs, tooShort(ptr, 1))
			continue
		}
		if prev, ok := seen[name]; ok {
			errs = append(errs, duplicateItem(ptr))
			_ = prev
			continue
		}
		seen[name] = i
		out = append(out, name)
	}
	return out, errs
}

func validateIndexes(qtype string, indexes []int, nChoices int, present bool) []problem.FieldError {
	if qtype == quizTypeJudge {
		if present && len(indexes) > 0 {
			return []problem.FieldError{inconsistent("/correct_choice_indexes", "/quiz_type")}
		}
		return nil
	}
	if !present {
		return []problem.FieldError{tooFew("/correct_choice_indexes", 1)}
	}
	if qtype == quizTypeSingle && len(indexes) != 1 {
		if len(indexes) == 0 {
			return []problem.FieldError{tooFew("/correct_choice_indexes", 1)}
		}
		return []problem.FieldError{tooMany("/correct_choice_indexes", 1)}
	}
	if qtype == quizTypeMultiple && len(indexes) < 1 {
		return []problem.FieldError{tooFew("/correct_choice_indexes", 1)}
	}
	var errs []problem.FieldError
	seen := map[int]int{}
	maxIdx := float64(nChoices - 1)
	for i, idx := range indexes {
		ptr := "/correct_choice_indexes/" + strconv.Itoa(i)
		if idx < 0 || idx >= nChoices {
			errs = append(errs, outOfRange(ptr, 0, max(0, maxIdx)))
			continue
		}
		if prev, ok := seen[idx]; ok {
			errs = append(errs, duplicateItem(ptr))
			_ = prev
			continue
		}
		seen[idx] = i
	}
	return errs
}

func validateJudge(qtype string, judge *bool, required bool) []problem.FieldError {
	if qtype == quizTypeJudge {
		if judge == nil && required {
			return []problem.FieldError{problem.AtPointer("/is_statement_true", problem.ReasonRequired, "required", nil)}
		}
		return nil
	}
	if judge != nil {
		return []problem.FieldError{inconsistent("/is_statement_true", "/quiz_type")}
	}
	return nil
}

func validateSubmission(qtype string, nChoices int, sub QuizSubmission) []problem.FieldError {
	var errs []problem.FieldError
	if qtype == quizTypeJudge {
		if len(sub.ChoiceIndexes) > 0 {
			errs = append(errs, inconsistent("/choice_indexes", "/is_statement_true"))
		}
		if sub.JudgeChoice == nil {
			errs = append(errs, problem.AtPointer("/is_statement_true", problem.ReasonRequired, "required", nil))
		}
		return errs
	}
	if sub.JudgeChoice != nil {
		errs = append(errs, inconsistent("/is_statement_true", "/choice_indexes"))
	}
	if qtype == quizTypeSingle && len(sub.ChoiceIndexes) != 1 {
		if len(sub.ChoiceIndexes) == 0 {
			errs = append(errs, tooFew("/choice_indexes", 1))
		} else {
			errs = append(errs, tooMany("/choice_indexes", 1))
		}
		return errs
	}
	if qtype == quizTypeMultiple && len(sub.ChoiceIndexes) < 1 {
		errs = append(errs, tooFew("/choice_indexes", 1))
		return errs
	}
	seen := map[int]int{}
	maxIdx := float64(nChoices - 1)
	for i, raw := range sub.ChoiceIndexes {
		idx := int(raw)
		ptr := "/choice_indexes/" + strconv.Itoa(i)
		if idx < 0 || idx >= nChoices {
			errs = append(errs, outOfRange(ptr, 0, max(0, maxIdx)))
			continue
		}
		if _, ok := seen[idx]; ok {
			errs = append(errs, duplicateItem(ptr))
			continue
		}
		seen[idx] = i
	}
	return errs
}
