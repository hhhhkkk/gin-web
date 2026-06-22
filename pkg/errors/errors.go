package errors

import "errors"

var (
	// Domain errors
	ErrInvalidTaskData   = errors.New("invalid task data")
	ErrTaskNotFound      = errors.New("task not found")
	ErrTaskAlreadyExists = errors.New("task already exists")
	ErrInvalidUserId     = errors.New("invalid user id")
	ErrInvalidFilePath   = errors.New("invalid file path")
	ErrInvalidFileName   = errors.New("invalid file name")

	// Infrastructure errors
	ErrDatabaseConnection  = errors.New("database connection failed")
	ErrRedisConnection     = errors.New("redis connection failed")
	ErrRepositoryOperation = errors.New("repository operation failed")

	// Application errors
	ErrInvalidRequest = errors.New("invalid request")
	ErrInternalServer = errors.New("internal server error")
)
