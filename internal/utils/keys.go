package utils

import "fmt"

var UserIdKey = "user_id"
var UserEmailKey = "email"
var UserRoleKey = "user_role"

var ActorIdKey = "actor_id"
var ActorNameKey = "actor_name"
var OwnerIdKey = "token_owner_id"
var ManagerBusinessesKey = "manager_business_ids"

const (
	RoleAdmin   = "Admin"
	RoleUser    = "User"
	RoleManager = "Manager"
)

func EmailVerificationKey(email string) string {
	return fmt.Sprintf("Email_Verification:%s", email)
}

func LoginVerificationKey(email string) string {
	return fmt.Sprintf("Login_Verification:%s", email)
}
func RefreshTokenKey(user_id string) string {
	return fmt.Sprintf("RefreshToken:%s", user_id)
}
func UserDetailkey(userid string) string {
	return fmt.Sprintf("User:%s", userid)
}
