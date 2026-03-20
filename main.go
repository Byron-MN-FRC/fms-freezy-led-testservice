package main

import (
	"encoding/json"
	"net/http"
	"time"
)

type Response struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

type RGB struct {
	R int `json:"r"`
	G int `json:"g"`
	B int `json:"b"`
}

type lightState struct {
	Color string `json:"color"`
	RGB   RGB    `json:"rgb"`
	Blink bool   `json:"blink"`
}

// Structure representing one light fixture
// Each lightState represents one light in the stack.
type teamStackLight struct {
	LightStates [2]lightState `json:"lightStates"`
}

// Structure that represents all of the team stack lights
type allStackLights struct {
	Red  [3]teamStackLight `json:"red"`
	Blue [3]teamStackLight `json:"blue"`
}

// cycleMode enables green cycling across all 12 light positions.
// Light positions are ordered:
//
//	0-5:  Blue[0][0], Blue[0][1], Blue[1][0], Blue[1][1], Blue[2][0], Blue[2][1]
//	6-11: Red[0][0],  Red[0][1],  Red[1][0],  Red[1][1],  Red[2][0],  Red[2][1]
var cycleMode = true

const totalLights = 12

var cycleColors = [4]RGB{
	{R: 255, G: 0, B: 0},   // Red
	{R: 0, G: 255, B: 0},   // Green
	{R: 0, G: 0, B: 255},   // Blue
	{R: 255, G: 255, B: 255}, // White
}

func buildCyclingState(pos int, colorIdx int) allStackLights {
	off := lightState{RGB: RGB{R: 0, G: 0, B: 0}, Blink: false}
	lit := lightState{RGB: cycleColors[colorIdx], Blink: false}

	var lights allStackLights
	for i := range lights.Blue {
		lights.Blue[i].LightStates = [2]lightState{off, off}
		lights.Red[i].LightStates = [2]lightState{off, off}
	}

	fixture := (pos % 6) / 2
	lightIdx := pos % 2
	if pos < 6 {
		lights.Blue[fixture].LightStates[lightIdx] = lit
	} else {
		lights.Red[fixture].LightStates[lightIdx] = lit
	}

	return lights
}

func handler(w http.ResponseWriter, r *http.Request) {
	resp := Response{
		Message: "Hello from Go HTTP service!",
		Status:  "success",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func teamStackLightGetHandler(w http.ResponseWriter, r *http.Request) {
	// Ensure the request is a GET request.
	// See the team_sign.go method: generateTeamNumberTexts for the template
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	var stackLights allStackLights

	if cycleMode {
		// Advance one position per second; calculated at request time.
		step := time.Now().UnixMilli() / 500
		pos := int(step % totalLights)
		colorIdx := int(step/totalLights) % len(cycleColors)
		stackLights = buildCyclingState(pos, colorIdx)
	} else {
		stackLights.Blue[0].LightStates = [2]lightState{
			{Color: "amber", Blink: false},
			{Color: "red", Blink: false}}
		stackLights.Blue[1].LightStates = [2]lightState{
			{Color: "amber", Blink: true},
			{Color: "purple", Blink: false}}
		stackLights.Blue[2].LightStates = [2]lightState{
			{Color: "amber", Blink: false},
			{Color: "navy", Blink: false}}

		stackLights.Red[0].LightStates = [2]lightState{
			{Color: "amber", Blink: true},
			{Color: "red", Blink: false}}
		stackLights.Red[1].LightStates = [2]lightState{
			{Color: "amber", Blink: true},
			{Color: "red", Blink: false}}
		stackLights.Red[2].LightStates = [2]lightState{
			{Color: "amber", Blink: true},
			{Color: "red", Blink: false}}
	}

	// Marshal the response payload.
	response, err := json.Marshal(stackLights)
	if err != nil {
		http.Error(w, "Failed to marshal team stacklights state", http.StatusInternalServerError)
		return
	}

	// Send the response.
	w.Header().Set("Content-Type", "application/json")
	w.Write(response)
}

func main() {
	http.HandleFunc("/api/freezy/team_stack_light", teamStackLightGetHandler)
	http.HandleFunc("/api", handler)
	http.ListenAndServe(":8080", nil)
}
