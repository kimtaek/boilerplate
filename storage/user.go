package storage

type User struct {
	ID                            int64
	Email, Username, PasswordHash string
	Status                        int32
	CreatedTs, UpdatedTs          int64
}
