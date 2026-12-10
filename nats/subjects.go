package nats

const (
	// User events
	SubjectUserCreated = "user.created"
	SubjectUserUpdated = "user.updated"
	SubjectUserDeleted = "user.deleted"

	// Trainer events
	SubjectTrainerRegistered = "trainer.registered"
	SubjectTrainerUpdated    = "trainer.updated"
	SubjectTrainerApproved   = "trainer.approved"
	SubjectTrainerRejected   = "trainer.rejected"
)
