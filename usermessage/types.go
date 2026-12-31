// Package usermessage defines the public JSON wire contract used to fetch
// resolved in-app messages. Campaign authoring, targeting, and publication
// types intentionally live in lantern-cloud rather than this package.
package usermessage

import "time"

const (
	// CapabilityUserMessagesV1 identifies both support for user messages and
	// version 1 of this wire contract.
	CapabilityUserMessagesV1 = "user_messages_v1"

	// MaxPollIntervalSeconds is the longest interval a server may recommend
	// between successful user-message requests.
	MaxPollIntervalSeconds = 5 * 60

	// Wire-size limits are measured in UTF-8 bytes, except
	// MaxSeenDisplayIDs, which limits the number of list entries.
	MaxLocaleLength       = 64
	MaxPlatformLength     = 32
	MaxAppVersionLength   = 64
	MaxSeenDisplayIDs     = 128
	MaxDisplayIDLength    = 128
	MaxDiagnosticIDLength = 128
	MaxMessageBodyLength  = 2048
	MaxButtonLabelLength  = 128
	MaxActionURLLength    = 2048
	MaxCardImageBytes     = 128 << 10
	MaxCardImageDimension = 1600
	MaxCardTitleLength    = 128
	MaxCardOverlineLength = 128
	MaxSupportedSurfaces  = 16
	MaxSupportedActions   = 32
)

// Surface identifies how a resolved message should be presented. Consumers
// must ignore messages with surfaces they do not support.
type Surface string

const (
	SurfaceSnackbar  Surface = "snackbar"
	SurfaceImageCard Surface = "image_card"
)

// ActionType identifies an allowlisted operation initiated by a message
// button. The absence of an Action means the message has no button action.
type ActionType string

const (
	ActionTypeOpenHTTPSURL ActionType = "open_https_url"
	ActionTypeOpenPlans    ActionType = "open_plans"
)

// ClientCapabilities identifies the wire version and presentation features
// that the requesting client can safely handle.
type ClientCapabilities struct {
	Version  string       `json:"version"`
	Surfaces []Surface    `json:"surfaces"`
	Actions  []ActionType `json:"actions,omitempty"`
}

// UserMessageRequest contains only the client context needed to resolve a
// message. Authentication and canonical user identity are supplied by the
// transport/account layer, not asserted in this payload.
type UserMessageRequest struct {
	Locale       string             `json:"locale"`
	Platform     string             `json:"platform"`
	AppVersion   string             `json:"app_version"`
	Capabilities ClientCapabilities `json:"capabilities"`
	// A published delivery has an immutable image. The response may omit its
	// bytes when this client already holds that delivery in its image cache.
	CachedCardDeliveryID string   `json:"cached_card_delivery_id,omitempty"`
	SeenDisplayIDs       []string `json:"seen_display_ids,omitempty"`
}

// UserMessageResponse lists the preferred message and, for an image card, an
// optional snackbar for clients whose local presentation conditions are unmet.
type UserMessageResponse struct {
	Message             *ResolvedUserMessage `json:"message,omitempty"`
	FallbackMessage     *ResolvedUserMessage `json:"fallback_message,omitempty"`
	PollIntervalSeconds int                  `json:"poll_interval_seconds"`
}

// ResolvedUserMessage is presentation-ready. It deliberately excludes
// campaign targeting and other backoffice-only state.
type ResolvedUserMessage struct {
	DisplayID   string     `json:"display_id"`
	CampaignID  string     `json:"campaign_id"`
	RevisionID  string     `json:"revision_id"`
	DeliveryID  string     `json:"delivery_id"`
	Surface     Surface    `json:"surface"`
	Locale      string     `json:"locale"`
	Body        string     `json:"body"`
	ButtonLabel string     `json:"button_label,omitempty"`
	Action      *Action    `json:"action,omitempty"`
	Card        *ImageCard `json:"card,omitempty"`
	ExpiresAt   time.Time  `json:"expires_at"`
}

// Action contains the data required for an allowlisted client operation.
// URL is required only for ActionTypeOpenHTTPSURL.
type Action struct {
	Type ActionType `json:"type"`
	URL  string     `json:"url,omitempty"`
}

// ImageCard is a localized, single-image message for a connected Action Mode user.
type ImageCard struct {
	Image    []byte `json:"image,omitempty"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Title    string `json:"title"`
	Overline string `json:"overline,omitempty"`
}
