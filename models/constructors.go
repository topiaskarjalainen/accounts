package models

func NewJournalEntry() JournalEntry {
	return JournalEntry{}
}

func NewPosting(journalEntry JournalEntry) Posting {
	return Posting{}
}
