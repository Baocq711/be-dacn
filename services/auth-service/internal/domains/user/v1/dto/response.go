package dto

type GetMeResponse struct {
	User *User
}

type UpdateMeResponse struct {
	User *User
}

type UploadAvatarResponse struct {
	AvatarUrl string
}
