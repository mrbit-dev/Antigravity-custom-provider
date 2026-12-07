package config

import "testing"

func TestValidateRejectsUnsafeGuardrails(t *testing.T) {
	c := Default()
	c.Guardrails.MaxConcurrent = 0
	if err := c.Validate(); err == nil {
		t.Fatal("expected invalid concurrency")
	}
	c = Default()
	c.Guardrails.MaxRetries = 99
	if err := c.Validate(); err == nil {
		t.Fatal("expected invalid retries")
	}
}
func TestValidateRejectsURLCredentials(t *testing.T) {
	if err := ValidateBaseURL("https://user:pass@example.com/v1"); err == nil {
		t.Fatal("expected URL credentials rejection")
	}
}
