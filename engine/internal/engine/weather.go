package engine

import (
	"math/rand"
	"time"
)

// WeatherNames maps weather state IDs to display names (from GM Manual).
var WeatherNames = map[int]string{
	0:  "Sunny",
	1:  "Partly Cloudy",
	2:  "Overcast",
	3:  "Light Rain",
	4:  "Moderate Rain",
	5:  "Heavy Rain",
	6:  "Thunderstorm",
	7:  "Gale",
	8:  "Hurricane",
	9:  "Hail",
	10: "Sleet",
	11: "Snow Flurries",
	12: "Moderate Snow",
	13: "Heavy Snow",
	14: "Blizzard",
}

// Weather transition messages broadcast to outdoor players.
var weatherTransitionMessages = map[[2]int]string{
	{0, 1}:   "A few clouds drift across the sky.",
	{0, 2}:   "The sky darkens and becomes overcast.",
	{1, 0}:   "The clouds overhead drift away, leaving only clear skies.",
	{1, 2}:   "The sky darkens as clouds gather overhead.",
	{2, 0}:   "The clouds break apart, revealing clear blue sky.",
	{2, 1}:   "The overcast sky begins to lighten as gaps appear in the clouds.",
	{2, 3}:   "A light rain begins to fall.",
	{3, 2}:   "The rain tapers off and the clouds begin to thin.",
	{3, 4}:   "The rain intensifies to a steady downpour.",
	{4, 3}:   "The rain lessens to a light drizzle.",
	{4, 5}:   "The rain grows heavier, driven by gusting wind.",
	{5, 4}:   "The downpour eases somewhat.",
	{5, 6}:   "Thunder rumbles in the distance as lightning flashes across the sky.",
	{6, 5}:   "The thunder fades, though heavy rain continues.",
	{6, 2}:   "The storm passes, leaving only overcast skies.",
	{2, 11}:  "Snowflakes begin to fall gently from the gray sky.",
	{11, 2}:  "The snow stops and the clouds begin to thin.",
	{11, 12}: "The snow picks up, falling more heavily now.",
	{12, 11}: "The snowfall lightens to scattered flurries.",
	{12, 13}: "It is snowing heavily.",
	{13, 12}: "The heavy snow begins to let up.",
	{13, 14}: "A howling blizzard descends, reducing visibility to almost nothing.",
	{14, 13}: "The blizzard eases to heavy snow.",
}

// weatherTransitions defines likely next states from each weather state.
// Each entry is [nextState, weight]. Higher weight = more likely.
var weatherTransitions = map[int][][2]int{
	0:  {{0, 60}, {1, 30}, {2, 10}},           // Sunny → stay, partly cloudy, overcast
	1:  {{0, 30}, {1, 40}, {2, 30}},           // Partly Cloudy → clear, stay, overcast
	2:  {{1, 20}, {2, 40}, {3, 25}, {11, 15}}, // Overcast → clearing, stay, rain, snow
	3:  {{2, 25}, {3, 40}, {4, 35}},           // Light Rain → clear, stay, moderate
	4:  {{3, 30}, {4, 35}, {5, 35}},           // Moderate Rain → lighter, stay, heavier
	5:  {{4, 35}, {5, 30}, {6, 35}},           // Heavy Rain → moderate, stay, storm
	6:  {{5, 40}, {2, 40}, {6, 20}},           // Thunderstorm → heavy rain, overcast, stay
	7:  {{5, 50}, {6, 30}, {7, 20}},           // Gale → heavy rain, storm, stay
	8:  {{7, 50}, {5, 30}, {8, 20}},           // Hurricane → gale, heavy rain, stay
	9:  {{2, 50}, {3, 30}, {9, 20}},           // Hail → overcast, rain, stay
	10: {{2, 40}, {11, 30}, {10, 30}},         // Sleet → overcast, flurries, stay
	11: {{2, 25}, {11, 35}, {12, 40}},         // Snow Flurries → overcast, stay, moderate
	12: {{11, 30}, {12, 35}, {13, 35}},        // Moderate Snow → flurries, stay, heavy
	13: {{12, 35}, {13, 35}, {14, 30}},        // Heavy Snow → moderate, stay, blizzard
	14: {{13, 50}, {14, 30}, {12, 20}},        // Blizzard → heavy, stay, moderate
}

// GetWeatherDesc returns a weather description for a given region.
func (e *GameEngine) GetWeatherDesc(region int) string {
	state := e.getWeatherState(region)

	if name, ok := WeatherNames[state]; ok {
		return name
	}

	return "Clear"
}

// weatherRoomDesc maps weather state IDs to immersive room description lines.
var weatherRoomDesc = map[int]string{
	1:  "A few white clouds drift lazily across an otherwise blue sky.",
	2:  "The sky above is heavy with gray clouds, blocking out the sun.",
	3:  "A light rain falls steadily, pattering softly on the ground.",
	4:  "A steady rain comes down, soaking everything in sight.",
	5:  "Heavy rain lashes down, driven by gusting winds.",
	6:  "Thunder rumbles overhead and lightning flickers through the roiling storm clouds.",
	7:  "A powerful gale tears through, bending trees and howling between every gap.",
	8:  "A furious hurricane rages, the wind a deafening roar and the rain nearly horizontal.",
	9:  "Chunks of ice clatter down from a bruised sky, bouncing off the ground in every direction.",
	10: "Wet sleet stings any exposed skin, half-rain half-ice, coating surfaces in a thin glaze.",
	11: "Light snowflakes drift down from gray clouds, dusting the ground in white.",
	12: "Snow falls steadily, blanketing everything in a deepening layer of white.",
	13: "Heavy snow swirls down in thick curtains, making it hard to see far.",
	14: "A howling blizzard rages, the world reduced to a churning wall of white.",
}

// GetRoomWeather returns a weather line for an outdoor room, or "" for indoor.
func (e *GameEngine) GetRoomWeather(roomNum int) string {
	room := e.rooms[roomNum]

	if room == nil {
		return ""
	}

	if !isOutdoorTerrain(room.Terrain) {
		return ""
	}

	state := e.getWeatherState(room.Region)

	if state == 0 {
		return ""
	}

	if desc, ok := weatherRoomDesc[state]; ok {
		return desc
	}

	return ""
}

// isOutdoorTerrain returns true if the terrain type is outdoors.
func isOutdoorTerrain(terrain string) bool {
	switch terrain {
	case "FOREST", "MOUNTAIN", "PLAIN", "SWAMP", "JUNGLE",
		"WASTE", "OUTDOOR_OTHER", "OUTDOOR_FLOOR", "AERIAL":
		return true
	}
	return false
}

func (e *GameEngine) shiftWeather(region, shift int) {
	e.weatherMu.Lock()
	defer e.weatherMu.Unlock()

	if e.RegionWeatherShift == nil {
		e.RegionWeatherShift = make(map[int]int)
	}

	e.RegionWeatherShift[region] += shift
}

func nextForcedWeather(current, shift int) int {
	if shift > 0 {
		switch current {
		case 0, 1, 2, 3, 4, 5:
			return current + 1

		case 6, 7, 8:
			return current

		case 9, 10, 11, 12, 13, 14:
			return 6
		}
	}

	if shift < 0 {
		switch current {
		case 1, 2, 3, 4, 5, 6, 7, 8:
			return current - 1

		case 9, 10, 11:
			return 2

		case 12, 13, 14:
			return current - 1
		}
	}

	return current
}

func (e *GameEngine) cmdWeather(player *Player) *CommandResult {
	room := e.rooms[player.RoomNumber]

	if room == nil || !isOutdoorTerrain(room.Terrain) {
		return &CommandResult{
			Messages: []string{
				"You cannot see the weather from here.",
			},
		}
	}

	state := e.getWeatherState(room.Region)

	desc := weatherRoomDesc[state]

	if desc == "" {
		desc = "The skies are clear."
	}

	return &CommandResult{
		Messages: []string{desc},
	}
}

// advanceWeather randomly transitions weather for all regions and broadcasts changes.
func (e *GameEngine) advanceWeather() {
	e.weatherMu.Lock()

	if e.RegionWeather == nil {
		e.weatherMu.Unlock()
		return
	}

	regionSet := make(map[int]bool)

	for _, room := range e.rooms {
		if room.Region > 0 {
			regionSet[room.Region] = true
		}
	}

	regionSet[0] = true

	// Collect messages to broadcast after releasing the lock.
	changes := make(map[int]string)

	for region := range regionSet {
		oldState := e.RegionWeather[region]
		newState := oldState

		shift := e.RegionWeatherShift[region]

		// Consume all accumulated magical weather shifts.
		delete(e.RegionWeatherShift, region)

		if shift != 0 {

			for shift != 0 {
				nextState := nextForcedWeather(newState, shift)

				if nextState == newState {
					break
				}

				newState = nextState

				if shift > 0 {
					shift--
				} else {
					shift++
				}
			}

		} else {

			// Normal weighted random weather progression.
			transitions := weatherTransitions[oldState]

			if len(transitions) == 0 {
				continue
			}

			totalWeight := 0

			for _, t := range transitions {
				totalWeight += t[1]
			}

			roll := rand.Intn(totalWeight)

			for _, t := range transitions {
				roll -= t[1]

				if roll < 0 {
					newState = t[0]
					break
				}
			}
		}

		if newState == oldState {
			continue
		}

		e.RegionWeather[region] = newState

		msg := weatherTransitionMessages[[2]int{
			oldState, newState,
		}]

		if msg == "" {
			if newState == 0 {
				msg = "The skies clear."
			} else if desc, ok := weatherRoomDesc[newState]; ok {
				msg = desc
			} else {
				msg = "The weather shifts."
			}
		}

		changes[region] = msg
	}

	e.weatherMu.Unlock()

	// Broadcast weather changes outside the lock.
	if e.localRoomBroadcast != nil {
		for num, room := range e.rooms {
			if msg, ok := changes[room.Region]; ok &&
				isOutdoorTerrain(room.Terrain) {

				e.localRoomBroadcast(num, []string{msg})
			}
		}
	}
}

// StartWeatherCycle starts a background goroutine that changes weather periodically.
func (e *GameEngine) StartWeatherCycle() {
	go func() {
		// Weather changes every 5-10 game hours (5-10 real minutes)
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			e.advanceWeather()
		}
	}()
}
