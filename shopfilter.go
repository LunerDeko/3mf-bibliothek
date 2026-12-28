// Filter nach Profil in der N3D-Ansicht: Alle, Split, MC, AMS, MakerWorld.
package main

import "strings"

const (
	profileAll = iota
	profileSplit
	profileMC
	profileAMS
	profileMakerWorld
)

var profileNames = []string{"Alle", "Split", "MC", "AMS", "MakerWorld"}

var profileTypes = map[int]string{profileSplit: "split", profileMC: "mc", profileAMS: "ams"}

// profileShown: gehört dieser Profil-Knopf zum Filter? link ist der bekannte
// MakerWorld-Link des Profils, leer = keiner.
func profileShown(filter int, p ProfileButton, link string) bool {
	switch filter {
	case profileSplit, profileMC, profileAMS:
		return p.Type == profileTypes[filter]
	case profileMakerWorld:
		return link != ""
	}
	return true
}

// designShown: hat das Design etwas, das zum Filter passt? Kostenlose Designs
// gibt es nur über MakerWorld.
func designShown(filter int, d Design, external map[string]string) bool {
	switch {
	case filter <= profileAll || filter >= len(profileNames):
		return true
	case d.Entitled && freeDesign(d):
		return filter == profileMakerWorld
	}
	for _, p := range officialProfiles(d) {
		if profileShown(filter, p, external[strings.ToLower(fileName(d.Slug, p.File))]) {
			return true
		}
	}
	return false
}
