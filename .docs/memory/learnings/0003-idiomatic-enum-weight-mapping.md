# Learning 0003 — Idiomatic enum weight mapping for risk aggregation

- **Type**: implementation pattern (reusable)
- **Date**: 2026-06-19
- **Layer**: 1-domain
- **Applies to**: rules, entities

## The pattern

When aggregating risk signals to find the maximum severity (e.g., `CRITICAL > HIGH > MEDIUM > LOW`), a naive implementation results in deeply nested, brittle `if / else if` chains. This pollutes the business logic and makes it hard to introduce new risk levels.

The pattern is: **Map string-based enums to integer weights** using a dedicated helper function, and use a simple greater-than comparator.

## The decision rule (automatic)

Whenever you need to evaluate precedence or aggregate string-based hierarchical enums (like `RiskLevel`), do NOT use boolean logical chains. 

Instead:
1. Create a `weight(level Type) int` helper function leveraging a `switch`.
2. Iterate through the collection and retain the maximum using `if weight(current) > weight(max)`.

## The danger to avoid

- **Brittle logic**: Deep `if/else` logic (`if s.Level == Critical else if s.Level == High && risk != Critical`) is prone to missing permutations.
- **Code smell**: Cyclomatic complexity explodes unnecessarily.

## Idiomatic tool

```go
func riskWeight(level RiskLevel) int {
	switch level {
	case RiskLevelCritical: return 4
	case RiskLevelHigh:     return 3
	case RiskLevelMedium:   return 2
	case RiskLevelLow:      return 1
	default:                return 0
	}
}

// Usage:
risk := RiskLevelLow
for _, s := range signals {
	if riskWeight(s.Level) > riskWeight(risk) {
		risk = s.Level
	}
}
```
