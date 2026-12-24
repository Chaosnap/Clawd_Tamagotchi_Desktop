package game

// The tables of the game build on each other, so they are read in this order.
func init() {
	setItems()
	setFauna()
	setDishes()
	setCrops()
	setFurniture()
	setUses()
	setApps()
}
