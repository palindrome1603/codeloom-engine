package auth

import (
	"time"
)

// User represents a registered user
type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // Never send to client
	Name         string    `json:"name"`
	Tier         string    `json:"tier"` // "free", "pro", "enterprise"
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
	
	// Usage tracking
	APICallsThisMonth int `json:"api_calls_this_month"`
	StorageUsedMB     int `json:"storage_used_mb"`
	
	// Subscription
	StripeCustomerID   string     `json:"-"`
	SubscriptionStatus string     `json:"subscription_status"` // "active", "canceled", "past_due"
	SubscriptionEndsAt *time.Time `json:"subscription_ends_at,omitempty"`
}

// UserRepository defines database operations for users
type UserRepository interface {
	// Create inserts a new user
	Create(user *User) error
	
	// GetByID retrieves a user by ID
	GetByID(id string) (*User, error)
	
	// GetByEmail retrieves a user by email
	GetByEmail(email string) (*User, error)
	
	// Update updates user fields
	Update(user *User) error
	
	// Delete deletes a user
	Delete(id string) error
	
	// UpdateLastLogin updates the last login timestamp
	UpdateLastLogin(id string) error
	
	// IncrementAPIUsage increments API call counter
	IncrementAPIUsage(id string) error
	
	// ResetMonthlyUsage resets monthly counters (run monthly)
	ResetMonthlyUsage() error
}

// RegisterRequest is the request to register a new user
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

// LoginRequest is the request to log in
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse is the response after successful auth
type AuthResponse struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}

// Validate validates register request
func (r *RegisterRequest) Validate() error {
	if r.Email == "" {
		return ErrInvalidEmail
	}
	if len(r.Password) < 8 {
		return ErrPasswordTooShort
	}
	if r.Name == "" {
		return ErrNameRequired
	}
	return nil
}

// Validate validates login request
func (l *LoginRequest) Validate() error {
	if l.Email == "" {
		return ErrInvalidEmail
	}
	if l.Password == "" {
		return ErrPasswordRequired
	}
	return nil
}
