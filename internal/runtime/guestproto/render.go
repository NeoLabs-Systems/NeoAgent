package guestproto

// RenderPath is where the guest draws pages off screen.
const RenderPath = "/browser/render"

// RenderRequest asks for a picture of a page that is sent along whole.
type RenderRequest struct {
	// Files are the pages and what they load, by file name.
	Files map[string]string `json:"files"`
	// Open names the file to draw.
	Open   string `json:"open"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	// Scale is how many pixels one CSS pixel becomes; 0 is 1.
	Scale float64 `json:"scale,omitempty"`
	// PDF asks for a PDF in the page sizes of the document, not a PNG.
	PDF bool `json:"pdf,omitempty"`
}

// Rendering is a drawn page.
type Rendering struct {
	// Content is the PNG or PDF.
	Content []byte `json:"content"`
	// Page is the document as it was after its scripts ran; empty for a PDF.
	Page string `json:"page,omitempty"`
}
