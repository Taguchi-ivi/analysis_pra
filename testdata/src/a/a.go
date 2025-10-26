package a

func f() {
	// The pattern can be written in regular expression.
	// 修正後のコード
	var gopher int // want "identifier is gopher"
	print(gopher)  // want "identifier is gopher"
}
