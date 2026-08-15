package retainer

import (
	"context"
	"example.com/go71/record"
)

func Process(ctx context.Context, values []record.RetentionRecord, deliver func(record.RetentionRecord) error) error {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		select { case <-ctx.Done(): return ctx.Err(); default: }
		if _, ok := seen[value.ID]; ok { continue }
		seen[value.ID] = struct{}{}
		if err := record.Validate(value); err != nil { return err }
		if err := deliver(value.Clone()); err != nil { return err }
	}
	return nil
}
