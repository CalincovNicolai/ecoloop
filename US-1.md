As a new user
I want to create an account
So that I can use the platform

Acceptance Criteria

User must provide:

Email (unique)

Password (min 8 chars)

Organization name

Organization type (Donor / NGO / Operator / Processor / Farmer)

Email uniqueness is validated

Password is hashed

User is auto-assigned as ORG_ADMIN

User receives JWT token on successful login

User cannot access protected endpoints without authentication