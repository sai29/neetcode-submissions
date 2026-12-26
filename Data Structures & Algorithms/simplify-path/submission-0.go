func simplifyPath(path string) string {
	stack := []string{}
	parts := strings.Split(path, "/")

	for _, char := range parts {
		switch char {
		case "..":
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			
		case "." , "":
		default:
			stack = append(stack, char)
		}
	}
	return "/" + strings.Join(stack, "/")

}
