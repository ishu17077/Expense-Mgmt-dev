package helpers

import "strings"

type RuleType int

var ruleTypeMap map[string]RuleType

func init() {
	ruleTypeMap = make(map[string]RuleType, len(stringRuleType))
	for i, ruleType := range stringRuleType {
		ruleTypeMap[ruleType] = RuleType(i)
	}
}

func (ruleType RuleType) ToString() string {
	if int(ruleType) < 0 && int(ruleType) >= len(accessLevelStrings) {
		return stringRuleType[0]
	}
	return accessLevelStrings[ruleType]
}

func RuleTypeParser(ruleType string) Status {
	ruleType = strings.ToUpper(ruleType)
	c, ok := statusMap[ruleType]
	if !ok {
		return Status(PENDING)
	}
	return c
}

const (
	PERCENTAGE_OF_GROUP RuleType = iota
	MINIMUM_COUNT
	ROLE_OVERRIDE
	EMPLOYEE_OVERRIDE
)

var stringRuleType []string = []string{
	"PERCENTAGE_OF_GROUP",
	"MINIMUM_COUNT",
	"ROLE_OVERRIDE",
	"EMPLOYEE_OVERRIDE",
}
