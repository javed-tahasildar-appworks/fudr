package dto

type AddressDTO struct {
	Country string `json:"country,omitempty"`
	Street1 string `json:"street1,omitempty"`
	Street2 string `json:"street2,omitempty"`
	City    string `json:"city,omitempty"`
	State   string `json:"state,omitempty"`
	Zip     string `json:"zip,omitempty"`
}

type UserRequest struct {
	FirstName     string       `json:"firstName,omitempty"`
	LastName      string       `json:"lastName,omitempty"`
	Email         string       `json:"email,omitempty"`
	PasswordHash  string       `json:"passwordHash,omitempty"`
	Role          string       `json:"role,omitempty"`
	EmailVerified bool         `json:"emailVerified,omitempty"`
	Phone         string       `json:"phone,omitempty"`
	LoyaltyPoints int          `json:"loyaltyPoints,omitempty"`
	Addresses     []AddressDTO `json:"addresses,omitempty"`
}

type UserResponse struct {
	Data  interface{} `json:"data,omitempty"`
	Error string      `json:"error,omitempty"`
}

