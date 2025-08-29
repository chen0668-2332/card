package main

func main() {

	cards := deck{"方块A", newcard()}
	cards = append(cards, "黑桃六", "红桃九")

	cards.Print()

}

func newcard() string {
	return "方块五"
}
