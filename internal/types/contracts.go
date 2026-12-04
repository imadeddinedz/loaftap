// Contracts defines shared cross-package callback types and documented module APIs
// so parallel workers build independent packages against compiler-checked signatures.
package types

import "context"

// AuditRunner executes a single-URL static or CDP audit trace.
type AuditRunner func(ctx context.Context, cfg AuditConfig) (*AuditTrace, error)

// DiffRunner statistically compares two traces according to configured CI thresholds.
type DiffRunner func(base, pr *AuditTrace, thresh DiffThresholds) *DiffReport
