package models

type UserClaims struct {
	UserID      string
	Email       string
	Role        string
	Verified    bool
	Blacklisted bool
	OwnerID     string // This is only set for managers: the owner whose account they act on... So the middleware can swap the user id for the owner id ... I din't want to have to rewrite a lot of things
}
