package summarizer

import "encoding/json"

func buildPrompt(manifests []string, markdown bool) string {
	// Strings always have a JSON representation, including paths with Unicode.
	paths, _ := json.MarshalIndent(manifests, "", "  ")
	format := "Return only the text to display in the overlay."
	if markdown {
		format = "Return the summary as Markdown. Use headings, emphasis, lists, tables, quotes, and code as needed to follow the user's formatting instructions. Use text for references and keep the summary compact."
	}
	return `You write the live activity summary for suzico, a browser overlay for coding activity.
Use the snapshot manifests listed below, ordered from oldest to newest. Each manifest has observed_at and observations. An observation's file is relative to its manifest directory. An error or truncated flag means the observation is incomplete.
Use the listed observations as read-only reference data. Base the summary on recorded changes and distinguish uncertain activity from observed facts. Keep credentials and other secrets out of the public summary.
Follow the user's language and formatting instructions. ` + format + `

Snapshot manifests:
` + string(paths) + "\n"
}
