package retry_test

import (
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
	retry "github.com/larsartmann/go-retry"
)

func TestValidate_RejectsInvalidMaxDelay(t *testing.T) {
	t.Parallel()

	cfg := retry.Config{MaxAttempts: 1, InitialDelay: 1, MaxDelay: 0, Multiplier: 2}
	err := cfg.Validate()

	if errorfamily.Classify(err) != errorfamily.Rejection {
		t.Fatalf("expected Rejection for MaxDelay=0, got %v (family: %s)",
			err, errorfamily.Classify(err))
	}
}

func TestDefaultConfig_IsValid(t *testing.T) {
	t.Parallel()

	cfg := retry.DefaultConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("DefaultConfig should be valid: %v", err)
	}
}

func TestFromPolicy_MapsRetryPolicy(t *testing.T) {
	t.Parallel()

	policy := errorfamily.Transient.RetryPolicy()
	cfg := retry.FromPolicy(policy)

	if cfg.MaxAttempts != policy.MaxAttempts {
		t.Fatalf("expected MaxAttempts=%d, got %d", policy.MaxAttempts, cfg.MaxAttempts)
	}

	if cfg.InitialDelay != policy.MinDelay {
		t.Fatalf("expected InitialDelay=%v, got %v", policy.MinDelay, cfg.InitialDelay)
	}

	if cfg.MaxDelay != policy.MaxDelay {
		t.Fatalf("expected MaxDelay=%v, got %v", policy.MaxDelay, cfg.MaxDelay)
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("converted policy should be valid: %v", err)
	}
}

func TestFromPolicy_PreservesDefaultLoopSettings(t *testing.T) {
	t.Parallel()

	cfg := retry.FromPolicy(errorfamily.Transient.RetryPolicy())
	defaults := retry.DefaultConfig()

	if cfg.Multiplier != defaults.Multiplier {
		t.Fatalf("expected default Multiplier=%v, got %v", defaults.Multiplier, cfg.Multiplier)
	}

	if cfg.IsRetryable == nil {
		t.Fatal("expected default IsRetryable predicate")
	}
}

func TestFromPolicy_NonRetryableFamilyIsInvalidForLoop(t *testing.T) {
	t.Parallel()

	cfg := retry.FromPolicy(errorfamily.Rejection.RetryPolicy())
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected non-retryable family policy to require caller configuration")
	}
}
