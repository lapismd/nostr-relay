// Package protocol defines the Buzz event kinds the lean relay still stores.
// Agent, persona, and runtime kinds are no longer part of this relay.
package protocol

import "fiatjaf.com/nostr"

const (
	KindPresence                  nostr.Kind = 20001
	KindTyping                    nostr.Kind = 20002
	KindPresenceSnapshot          nostr.Kind = 40902
	KindMemberAddedNotification   nostr.Kind = 44100
	KindMemberRemovedNotification nostr.Kind = 44101
)

// IsWebSocketOnly reports ephemeral kinds that the HTTP bridge must reject
// because their semantics require a live connection.
func IsWebSocketOnly(kind nostr.Kind) bool {
	return kind == KindPresence || kind == KindTyping
}

// IsBuzzRegular reports high-numbered kinds that Buzz defines as append-only
// even though some Nostr libraries only classify the 1..9999 range as regular.
func IsBuzzRegular(kind nostr.Kind) bool {
	return kind == KindMemberAddedNotification || kind == KindMemberRemovedNotification
}
