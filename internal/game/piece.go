package game

// Piece is a piece of furniture that stands in one of his rooms.
type Piece struct {
	ID   string `json:"id"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Flip bool   `json:"f,omitempty"`
	Off  bool   `json:"o,omitempty"`  // switched off
	Pic  int    `json:"p,omitempty"`  // number of the painting in the frame
	On   int    `json:"on,omitempty"` // height of the table below it
}
