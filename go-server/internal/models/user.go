package models

// User is a persisted API user.
type User struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// CreateUserRequest is the JSON body accepted by POST /adduser.
type CreateUserRequest struct {
	Name string `json:"name"`
}

// ErrorResponse is the common JSON error shape returned by the API.
type ErrorResponse struct {
	Error string `json:"error"`
}

// ActiveUsersResponse contains the current bounded activity list.
type ActiveUsersResponse struct {
	Status string   `json:"status"`
	Active []string `json:"active"`
}

// SlowResponse contains the arithmetic result returned by GET /slow.
type SlowResponse struct {
	Result int64 `json:"result"`
}

// ExampleResponse is returned by GET /wrong.
type ExampleResponse struct {
	Message string `json:"msg"`
	Data    int    `json:"data"`
}
