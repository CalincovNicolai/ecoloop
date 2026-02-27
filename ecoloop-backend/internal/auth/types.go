package auth

import "time"

const RoleOrgAdmin = "ORG_ADMIN"

type OrganizationType string

const (
	OrganizationTypeDonor     OrganizationType = "Donor"
	OrganizationTypeNGO       OrganizationType = "NGO"
	OrganizationTypeOperator  OrganizationType = "Operator"
	OrganizationTypeProcessor OrganizationType = "Processor"
	OrganizationTypeFarmer    OrganizationType = "Farmer"
)

func IsValidOrganizationType(v OrganizationType) bool {
	switch v {
	case OrganizationTypeDonor, OrganizationTypeNGO, OrganizationTypeOperator, OrganizationTypeProcessor, OrganizationTypeFarmer:
		return true
	default:
		return false
	}
}

type User struct {
	Email            string
	PasswordHash     string
	OrganizationName string
	OrganizationType OrganizationType
	Role             string
	CreatedAt        time.Time
}

type RegisterInput struct {
	Email            string           `json:"email"`
	Password         string           `json:"password"`
	OrganizationName string           `json:"organization_name"`
	OrganizationType OrganizationType `json:"organization_type"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Claims struct {
	Sub              string           `json:"sub"`
	Role             string           `json:"role"`
	OrganizationName string           `json:"organization_name"`
	OrganizationType OrganizationType `json:"organization_type"`
	Exp              int64            `json:"exp"`
	Iat              int64            `json:"iat"`
}
