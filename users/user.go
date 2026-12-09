package users

type User struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func CreateUser(name, email, password string) User {
	id := nextId
	nextId++
	return User{Id: id, Name: name, Email: email, Password: password}
}

var nextId = 1

var Users = []User{
	CreateUser("Ian Kariuki", "ian@gmail.com", "ian123"),
	CreateUser("Jeff Gitonga", "jeff@gmail.com", "jeff123"),
	CreateUser("Joe Doe", "joe@gmail.com", "joe123"),
}

func Append(user User) User {
	user.Id = nextId
	nextId++
	Users = append(Users, user)
	return user
}
