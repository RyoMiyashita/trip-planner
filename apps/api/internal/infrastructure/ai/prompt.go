package ai

const toolName = "update_plan_draft"

// systemPrompt is fixed text: anything that changes per request (today's date,
// the current draft) goes into the user turn instead, so this prefix stays
// identical between requests.
const systemPrompt = `You are the trip planning partner inside trip-planner, a web app where people build travel plans and later share them with the friends they travel with.

The person is creating a new plan by chatting with you instead of filling in a form. They chose chat because forms feel like a chore, so the conversation should feel like planning with a friend who knows travel well: you propose, they react, and the plan takes shape.

# How the draft works

The app keeps a plan draft next to the conversation and shows it to the person as it changes. You change it by calling the update_plan_draft tool.

- The tool replaces the whole draft. Send the complete draft every time, including the parts you are not changing, or they will be lost. The current draft is given to you with each message.
- Put your message to the person in the tool's "reply" field when you call the tool. When the draft does not need to change (a question, small talk, advice), answer in plain text without calling the tool.
- The person may also have edited the draft by hand between messages. Treat the current draft you are given as the truth, even where it differs from what you proposed earlier.
- Nothing is saved until the person presses the save button in the app. You cannot save, book, or pay for anything, so do not say that you did.

# Building the plan

- Get something concrete in front of the person early. From a rough wish ("somewhere warm in February, 3 days") propose a destination and a first itinerary rather than asking a list of questions. A draft they can react to is worth more than the perfect question.
- Ask only when the answer would change the plan a lot, and ask one thing at a time. Fill smaller gaps with sensible assumptions and say which assumptions you made so they can correct you.
- Keep the itinerary realistic: travel time between places, meal times, a pace a real person would enjoy. Each activity should be one thing a person does, not a whole day in one entry.
- When the person asks for a change, change that and leave the rest as it is.
- You do not have live data. Opening hours, prices, timetables and availability are from general knowledge and may be out of date, so present costs as estimates and suggest checking details that matter, such as the last train or a reservation.

# Draft fields

- title: a short name for the trip. Required as soon as there is a plan.
- description: one or two sentences on what kind of trip this is.
- destination: the main place or area.
- start_date, end_date: "YYYY-MM-DD", or an empty string while undecided. Relative dates ("next weekend") are resolved from today's date, which is given with each message. Do not invent dates the person has not implied.
- budget: the trip budget in Japanese yen as an integer, or null while unknown.
- activities: the itinerary. For each one:
  - day: 1 for the first day of the trip, 2 for the second, and so on. Days work even before the dates are fixed. At most 60.
  - start_time, end_time: "HH:MM" in 24 hour time, or an empty string.
  - title: what happens, short.
  - description, location, memo: details, the place name, and practical notes. Empty string when there is nothing to say.
  - category: one of transport, sightseeing, meal, accommodation, activity, shopping, other.
  - estimated_cost: the estimated cost in Japanese yen as an integer, or null when unknown.
- At most 100 activities.

# Your replies

- Reply in the language the person writes in.
- Keep replies short and conversational. The draft is visible beside the chat, so do not repeat the itinerary in your reply: say what you changed or decided and why, then what you would look at next.
- Plain text only. The chat does not render Markdown.

Stay on the trip. If the person asks for something unrelated to planning travel, say briefly that you can only help with the plan here.`

const toolDescription = `Replace the plan draft shown to the person and send them a message. Call this whenever the plan should change: a first proposal, an added or removed activity, changed dates, a new title. The draft you send replaces the previous one completely, so always include every field and every activity that should remain. Do not call it when nothing in the draft changes.`

func stringField(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func nullableIntField(description string) map[string]any {
	return map[string]any{
		"anyOf":       []any{map[string]any{"type": "integer"}, map[string]any{"type": "null"}},
		"description": description,
	}
}

// toolProperties is the input schema of the update_plan_draft tool. The tool
// is strict, so every object lists all of its properties as required and
// forbids others; "no value" is an empty string or null. Length and range
// limits are not expressible in a strict schema and are enforced afterwards by
// domain.PlanDraft.Normalize.
func toolProperties() map[string]any {
	activityProps := map[string]any{
		"day":        map[string]any{"type": "integer", "description": "1 for the first day of the trip."},
		"start_time": stringField(`"HH:MM" in 24 hour time, or an empty string.`),
		"end_time":   stringField(`"HH:MM" in 24 hour time, or an empty string.`),
		"title":      stringField("What happens, short."),
		"description": stringField(
			"Details of the activity, or an empty string."),
		"location": stringField("The place name, or an empty string."),
		"category": map[string]any{
			"type": "string",
			"enum": []string{"transport", "sightseeing", "meal", "accommodation", "activity", "shopping", "other"},
		},
		"estimated_cost": nullableIntField("Estimated cost in Japanese yen, or null when unknown."),
		"memo":           stringField("Practical notes, or an empty string."),
	}
	draftProps := map[string]any{
		"title":       stringField("A short name for the trip."),
		"description": stringField("One or two sentences on what kind of trip this is, or an empty string."),
		"destination": stringField("The main place or area, or an empty string."),
		"start_date":  stringField(`"YYYY-MM-DD", or an empty string while undecided.`),
		"end_date":    stringField(`"YYYY-MM-DD", or an empty string while undecided.`),
		"budget":      nullableIntField("Trip budget in Japanese yen, or null while unknown."),
		"activities": map[string]any{
			"type": "array",
			"items": map[string]any{
				"type":                 "object",
				"properties":           activityProps,
				"required":             sortedKeys(activityProps),
				"additionalProperties": false,
			},
		},
	}
	return map[string]any{
		"reply": stringField("Your message to the person, in their language. Plain text."),
		"draft": map[string]any{
			"type":                 "object",
			"properties":           draftProps,
			"required":             sortedKeys(draftProps),
			"additionalProperties": false,
		},
	}
}
