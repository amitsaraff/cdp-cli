package gemini

import "strings"

// Provider completion controls must agree with two consecutive exact snapshots.
// A transport error or changed response invalidates the previous confirmation.
type answerCompletion struct {
	text  string
	count int
}

func (c *answerCompletion) observe(observation detailObservation, conversationID string, err error) bool {
	if err != nil || !observation.RouteMatches || observation.ConversationID != conversationID || observation.AnswerCount == 0 || strings.TrimSpace(observation.Text) == "" || observation.Streaming || !observation.CompletionReady {
		*c = answerCompletion{}
		return false
	}
	confirmed := c.text == observation.Text && c.count == observation.AnswerCount
	c.text, c.count = observation.Text, observation.AnswerCount
	return confirmed
}

const renderedProviderErrorCode = "gemini_provider_reply_error"

// The Gemini UI renders these provider failures as completed model responses.
// Match whole, known messages so quoting part of an error in an answer stays valid.
func renderedProviderError(text string) bool {
	text = strings.Join(strings.Fields(strings.ReplaceAll(text, "’", "'")), " ")
	switch text {
	case "Sorry, something went wrong. Please try your request again.",
		"I seem to be encountering an error. Can I try something else for you?",
		"I'm having a hard time fulfilling your request. Can I help you with something else instead?":
		return true
	default:
		return false
	}
}
