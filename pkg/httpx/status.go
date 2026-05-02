package httpx

var statusMessages = map[int]string{
	200: "OK",
	201: "Created",
	204: "No Content",
	301: "Moved Permanently",
	302: "Found",
	400: "Bad Request",
	401: "Unauthorized",
	403: "Forbidden",
	404: "Not Found",
	405: "Method Not Allowed",
	413: "Content Too Large",
	500: "Internal Server Error",
	505: "HTTP Version Not Supported",
}

func StatusText(code int) string {
	if text, ok := statusMessages[code]; ok {
		return text
	}
	return "Unknown"
}
