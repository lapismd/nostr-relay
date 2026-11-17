package zooid

import (
	"context"
	"fiatjaf.com/nostr"
	"fiatjaf.com/nostr/nip29"
	"fmt"
	"slices"
)

func (instance *Instance) validateCountVisibility(ctx context.Context, filter nostr.Filter) error {
	for key, values := range filter.Tags {
		if len(key) != 1 || len(values) == 0 {
			return errUnsafeCountFilter
		}
	}

	groups := filter.Tags["h"]
	if len(groups) > 0 {
		if len(filter.Kinds) == 0 {
			return errUnsafeCountFilter
		}
		for _, kind := range filter.Kinds {
			if slices.Contains(nip29.MetadataEventKinds, kind) {
				return errUnsafeCountFilter
			}
		}
		pubkey, authenticated := authenticatedPubkey(ctx)
		for _, group := range groups {
			event := nostr.Event{Kind: nostr.KindSimpleGroupChatMessage, Tags: nostr.Tags{{"h", group}}}
			if !authenticated {
				if !instance.CanAnonymousRead(event) {
					return fmt.Errorf("group is not visible to this client")
				}
				continue
			}
			if !instance.Groups.CanRead(pubkey, event) {
				return fmt.Errorf("group is not visible to this client")
			}
		}
		return nil
	}

	// Without an explicit group scope, a filter can match both non-group and
	// private group events. Refuse it until that visibility union is represented
	// directly in SQL; never derive a count by downloading matching events.
	return errUnsafeCountFilter
}
