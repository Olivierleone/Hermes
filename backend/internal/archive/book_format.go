package archive

// IsCBZ identifies ZIP-backed comic archives, including
// archives opened through the secure filesystem wrapper.
func IsCBZ(book Book) bool {
	switch value := book.(type) {
	case *CBZ:
		return true
	case *securedArchive:
		return IsCBZ(value.Book)
	default:
		return false
	}
}
