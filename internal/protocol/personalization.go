package protocol

// PersonalizationStyle selects the overall tone of assistant replies.
type PersonalizationStyle string

// PersonalizationLevel controls one adjustable personalization dimension.
type PersonalizationLevel string

const (
	PersonalizationStyleDefault      PersonalizationStyle = "default"
	PersonalizationStyleProfessional PersonalizationStyle = "professional"
	PersonalizationStyleFriendly     PersonalizationStyle = "friendly"
	PersonalizationStyleDirect       PersonalizationStyle = "direct"
	PersonalizationStyleImaginative  PersonalizationStyle = "imaginative"
	PersonalizationStyleEfficient    PersonalizationStyle = "efficient"
	PersonalizationStyleSarcastic    PersonalizationStyle = "sarcastic"
)

const (
	PersonalizationLevelReduced  PersonalizationLevel = "reduced"
	PersonalizationLevelDefault  PersonalizationLevel = "default"
	PersonalizationLevelEnhanced PersonalizationLevel = "enhanced"
)

// PersonalizationSettings controls reply style and formatting preferences.
type PersonalizationSettings struct {
	Style         PersonalizationStyle `json:"style"`
	Friendliness  PersonalizationLevel `json:"friendliness"`
	Enthusiasm    PersonalizationLevel `json:"enthusiasm"`
	Emoji         PersonalizationLevel `json:"emoji"`
	Visualization PersonalizationLevel `json:"visualization"`
	HeadingsLists PersonalizationLevel `json:"headingsLists"`
}
