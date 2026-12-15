package api

import "github.com/demen1n/ember-studio/internal/config"

// Settings returns the settings of the program. A broken file gives the
// defaults: the window must open anyway.
func (a *App) Settings() config.Settings {
	s, err := a.settings.Load()
	if err != nil {
		a.log.Warn("settings not read, defaults are used", errAttrs(err)...)
	}
	return s
}

// SaveSettings replaces the settings of the program.
func (a *App) SaveSettings(s config.Settings) error {
	return a.settings.Save(s)
}
