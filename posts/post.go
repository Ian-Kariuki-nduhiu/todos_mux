package posts

type Post struct {
	Id      int    `json:"id"`
	Image   string `json:"image"`
	Caption string `json:"caption"`
	OwnerId int    `json:"ownerId"`
}

var Posts = []Post{
	{1, "http://192.168.0.189:8080/static/images/cat.jpg", "Cat images. Cats are cute", 1},
	{2, "http://192.168.0.189:8080/static/images/forest.jpg", "Having a walk in forest is an effective way of dealing with stress.", 2},
	{3, "http://192.168.0.189:8080/static/images/rose_flower.jpg", "Rose flower are beautiful. They can be used as presents for valentines", 3},
	{4, "http://192.168.0.189:8080/static/images/mushroom.jpg", "Mushroom can act as food or a decoration.But can also be poisonous", 1},
	{5, "http://192.168.0.189:8080/static/images/wallpaper1.jpg", "Wallpaper can change the appearance of your device. Choose one that best reflect your personality", 3},
}
