package desktop

import "fmt"

func defaultPersonalizationSettings() PersonalizationSettings {
	return PersonalizationSettings{
		Style:         PersonalizationStyleDefault,
		Friendliness:  PersonalizationLevelDefault,
		Enthusiasm:    PersonalizationLevelDefault,
		Emoji:         PersonalizationLevelDefault,
		Visualization: PersonalizationLevelDefault,
		HeadingsLists: PersonalizationLevelDefault,
	}
}

func normalizePersonalizationSettings(settings PersonalizationSettings) (PersonalizationSettings, error) {
	style, err := normalizePersonalizationStyle(settings.Style)
	if err != nil {
		return PersonalizationSettings{}, err
	}
	friendliness, err := normalizePersonalizationLevel(settings.Friendliness)
	if err != nil {
		return PersonalizationSettings{}, fmt.Errorf("friendliness: %w", err)
	}
	enthusiasm, err := normalizePersonalizationLevel(settings.Enthusiasm)
	if err != nil {
		return PersonalizationSettings{}, fmt.Errorf("enthusiasm: %w", err)
	}
	emoji, err := normalizePersonalizationLevel(settings.Emoji)
	if err != nil {
		return PersonalizationSettings{}, fmt.Errorf("emoji: %w", err)
	}
	visualization, err := normalizePersonalizationLevel(settings.Visualization)
	if err != nil {
		return PersonalizationSettings{}, fmt.Errorf("visualization: %w", err)
	}
	headingsLists, err := normalizePersonalizationLevel(settings.HeadingsLists)
	if err != nil {
		return PersonalizationSettings{}, fmt.Errorf("headings lists: %w", err)
	}
	return PersonalizationSettings{
		Style:         style,
		Friendliness:  friendliness,
		Enthusiasm:    enthusiasm,
		Emoji:         emoji,
		Visualization: visualization,
		HeadingsLists: headingsLists,
	}, nil
}

func normalizePersonalizationStyle(style PersonalizationStyle) (PersonalizationStyle, error) {
	switch style {
	case "":
		return PersonalizationStyleDefault, nil
	case PersonalizationStyleDefault,
		PersonalizationStyleProfessional,
		PersonalizationStyleFriendly,
		PersonalizationStyleDirect,
		PersonalizationStyleImaginative,
		PersonalizationStyleEfficient,
		PersonalizationStyleSarcastic:
		return style, nil
	default:
		return "", fmt.Errorf("unknown style %q", style)
	}
}

func normalizePersonalizationLevel(level PersonalizationLevel) (PersonalizationLevel, error) {
	switch level {
	case "":
		return PersonalizationLevelDefault, nil
	case PersonalizationLevelReduced,
		PersonalizationLevelDefault,
		PersonalizationLevelEnhanced:
		return level, nil
	default:
		return "", fmt.Errorf("unknown level %q", level)
	}
}

// GetPersonalizationSettings returns saved reply preferences or defaults.
func (a *App) GetPersonalizationSettings() PersonalizationSettings {
	stored := loadRawConfig().Personalization
	if stored == nil {
		return defaultPersonalizationSettings()
	}
	settings, err := normalizePersonalizationSettings(*stored)
	if err != nil {
		return defaultPersonalizationSettings()
	}
	return settings
}

// SavePersonalizationSettings validates and persists reply preferences.
func (a *App) SavePersonalizationSettings(req PersonalizationSettings) (PersonalizationSettings, error) {
	settings, err := normalizePersonalizationSettings(req)
	if err != nil {
		return PersonalizationSettings{}, wireError(err)
	}
	err = updateRawConfig(func(cfg *desktopConfig) error {
		cfg.Personalization = &settings
		return nil
	})
	if err != nil {
		return PersonalizationSettings{}, wireError(err)
	}
	return settings, nil
}
