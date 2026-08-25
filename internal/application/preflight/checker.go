package preflight

import (
	"context"
	"fmt"
)

type Checker struct {
	provider Provider
	rules    RuleSet
}

func New(provider Provider) *Checker { return &Checker{provider: provider, rules: RuleSet{}} }

func (c *Checker) Check(ctx context.Context, request Request) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	target, err := c.provider.Load(ctx, request.ServiceID, request.VersionID)
	if err != nil {
		return fmt.Errorf("load release target: %v", err)
	}
	if err := c.rules.Evaluate(target, request); err != nil {
		return fmt.Errorf("evaluate release target: %v", err)
	}
	return nil
}
