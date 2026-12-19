package status

const HTTP_200_OK int = 200
const HTTP_201_CREATED int = 201
const HTTP_404_NOT_FOUND int = 404
const HTTP_500_INTERNAL_ERROR = 500
const HTTP_403_FORBIDDEN int = 403

func StatusText(statusCode int) string {

	switch statusCode {
	case 200:
		return "OK"
	case 201:
		return "CREATED"
	case 404:
		return "NOT FOUND"
	case 403:
		return "FORBIDDEN"
	case 500:
		return "INTERNAL SERVER ERROR"
	default:
		return "INVALID STATUS CODE"
	}
}
