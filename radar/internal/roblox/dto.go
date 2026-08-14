package roblox

import "time"

type SortGame struct {
	UniverseID int64 `json:"universeId"`
	// RootPlaceID                  int64  `json:"rootPlaceId"`
	Name           string `json:"name"`
	PlayerCount    int64  `json:"playerCount"`
	TotalUpVotes   int64  `json:"totalUpVotes"`
	TotalDownVotes int64  `json:"totalDownVotes"`
	// IsSponsored    bool   `json:"isSponsored"`
	// NativeAdData                 string `json:"nativeAdData"`
	// MinimumAge                   int    `json:"minimumAge"`
	// AgeRecommendationDisplayName string `json:"ageRecommendationDisplayName"`
	// ContentMaturity              string `json:"contentMaturity"`
	GenreL1 string `json:"genreL1"`
}

type Sort struct {
	ContentType string `json:"contentType"`
	// GameSetTypeID   int    `json:"gameSetTypeId"`
	// GameSetTargetID int    `json:"gameSetTargetId"`
	// PrimarySortID   int    `json:"primarySortId"`
	// SecondarySortID int    `json:"secondarySortId"`
	// ID              string `json:"id"`
	SortID string `json:"sortId"`
	// AppliedFilters  string `json:"appliedFilters"`
	SortDisplayName string `json:"sortDisplayName"`
	TopicLayoutData struct {
		InfoText        string `json:"infoText"`
		PlayButtonStyle string `json:"playButtonStyle"`
	} `json:"topicLayoutData"`
	// TreatmentType string  `json:"treatmentType"`
	Games []SortGame `json:"games"`
}

type Game struct {
	ID          int64  `json:"id"`
	RootPlaceID int64  `json:"rootPlaceId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// SourceName        interface{} `json:"sourceName"`
	// SourceDescription interface{} `json:"sourceDescription"`
	// Creator struct {
	// 	ID               int    `json:"id"`
	// 	Name             string `json:"name"`
	// 	Type             string `json:"type"`
	// 	IsRNVAccount     bool   `json:"isRNVAccount"`
	// 	HasVerifiedBadge bool   `json:"hasVerifiedBadge"`
	// } `json:"creator"`
	// Price interface{} `json:"price"`
	// AllowedGearGenres         []string      `json:"allowedGearGenres"`
	// AllowedGearCategories     []interface{} `json:"allowedGearCategories"`
	// IsGenreEnforced           bool          `json:"isGenreEnforced"`
	// CopyingAllowed            bool          `json:"copyingAllowed"`
	Playing int64 `json:"playing"`
	// Visits                    int64         `json:"visits"`
	// MaxPlayers                int           `json:"maxPlayers"`
	Created time.Time `json:"created"`
	Updated time.Time `json:"updated"`
	// StudioAccessToApisAllowed bool          `json:"studioAccessToApisAllowed"`
	// CreateVipServersAllowed   bool          `json:"createVipServersAllowed"`
	// UniverseAvatarType        string        `json:"universeAvatarType"`
	Genre               string `json:"genre"`
	GenreL1             string `json:"genre_l1"`
	GenreL2             string `json:"genre_l2"`
	UntranslatedGenreL1 string `json:"untranslated_genre_l1"`
	// IsAllGenre          bool   `json:"isAllGenre"`
	// IsFavoritedByUser   bool   `json:"isFavoritedByUser"`
	FavoritedCount   int64  `json:"favoritedCount"`
	CanonicalURLPath string `json:"canonicalUrlPath"`
	// IsContentRestricted bool   `json:"isContentRestricted"`
}

type GameVotes struct {
	ID        int64 `json:"id"`
	UpVotes   int64 `json:"upVotes"`
	DownVotes int64 `json:"downVotes"`
}

type RecommendationGame struct {
	// CreatorID                    int         `json:"creatorId"`
	// CreatorName                  string      `json:"creatorName"`
	// CreatorType                  string      `json:"creatorType"`
	// CreatorHasVerifiedBadge      bool        `json:"creatorHasVerifiedBadge"`
	TotalUpVotes   int    `json:"totalUpVotes"`
	TotalDownVotes int    `json:"totalDownVotes"`
	UniverseID     int64  `json:"universeId"`
	Name           string `json:"name"`
	PlaceID        int64  `json:"placeId"`
	PlayerCount    int    `json:"playerCount"`
	// ImageToken     string `json:"imageToken"`
	IsSponsored bool `json:"isSponsored"`
	// NativeAdData         string `json:"nativeAdData"`
	// IsShowSponsoredLabel bool   `json:"isShowSponsoredLabel"`
	// Price                        interface{} `json:"price"`
	// AnalyticsIdentifier          interface{} `json:"analyticsIdentifier"`
	// GameDescription              string `json:"gameDescription"`
	// Genre                        string `json:"genre"`
	// MinimumAge                   int    `json:"minimumAge"`
	// AgeRecommendationDisplayName string `json:"ageRecommendationDisplayName"`
	// CanonicalURLPath             string `json:"canonicalUrlPath"`
}
