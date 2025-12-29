package scanner

import "time"

type Event struct {
	Descriprion string
	UserInput   string
	DateAt      time.Time
}

func NewEvent(descriprion string, userInput string) Event {
	return Event{
		Descriprion: descriprion,
		UserInput: userInput,
		DateAt: time.Now(),
	}
}
