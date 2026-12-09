package todo

type Todo struct {
	Id          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

var Todos []Todo = []Todo{
	{Id: 1, Title: "Golang", Description: "Learn golang"},
	{Id: 2, Title: "ReactNative", Description: "Learn ReactNative"},
	{Id: 3, Title: "FullStack", Description: "Build mobile app, frontend(react native), backend(golang)"},
}

var NextId int = 4
