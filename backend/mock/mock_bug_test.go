package mock

import (
	"encoding/json"
	"testing"

	"api-mocker/models"
)

func TestMatcherMatch_EmptyConditionsDoNotMatch(t *testing.T) {
	m := NewMatcher()
	if m.Match(json.RawMessage("[]"), ConditionContext{}) {
		t.Fatal("empty condition list should not match")
	}
}

func TestMatcherMatchRule_EqualsOperator(t *testing.T) {
	m := NewMatcher()
	ok := m.matchRule(models.ConditionRule{In: "query", Field: "status", Operator: "eq", Value: "ok"}, ConditionContext{
		Query: map[string]string{"status": "ok"},
	})
	if !ok {
		t.Fatal("eq should match equal query values")
	}
}

func TestGeneratorGenerateField_RefModelResolved(t *testing.T) {
	g := NewGenerator(func(projectID, modelName string) ([]models.BodyField, error) {
		return []models.BodyField{{Name: "id", Type: "string"}}, nil
	})
	got := g.generateField("p1", models.BodyField{Name: "user", Ref: "User"})
	m, ok := got.(map[string]interface{})
	if !ok {
		t.Fatalf("ref field type=%T, want map", got)
	}
	if _, has := m["id"]; !has {
		t.Fatalf("resolved ref missing id, got %#v", got)
	}
}

func TestMatcherMatchRule_UnknownOperatorDoesNotMatch(t *testing.T) {
	m := NewMatcher()
	ok := m.matchRule(models.ConditionRule{In: "query", Field: "x", Operator: "bogus", Value: "1"}, ConditionContext{
		Query: map[string]string{"x": "2"},
	})
	if ok {
		t.Fatal("unknown operator should not match unequal values")
	}
}
