package album

type Album struct {
    ID     string  `json:"id"`
    Title  string  `json:"title"`
    Artist string  `json:"artist"`
    Price  float64 `json:"price"`
}


func New(id, title, artist string, price float64) Album {
    return Album{ID: id, Title: title, Artist: artist, Price: price}
}

var album1 = New("1","Blue Train","John Coltrane", 56.99)
var album2 = New("2","Jeru","Gerry Mulligan",17.99)
var album3 = New("3","Sarah Vaughan and Clifford Brown","Sarah Vaughan",39.99)

var Albums = []Album{album1, album2, album3}

func GetAllAlbums() []Album{
	return Albums
}
