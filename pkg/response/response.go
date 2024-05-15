package response

type Response map[string]any

func Success(data any, message string) Response {
	msg := "Your request has been successfully processed"
	if message != "" {
		msg = message
	}
	return Response{
		"success": true,
		"message": msg,
		"data":    data,
	}
}

func Error(errorMsg any) Response {
	if _, ok := errorMsg.(string); ok {
		return Response{
			"errors":  make(map[string][]string),
			"success": false,
			"message": errorMsg,
		}
	}

	if _, ok := errorMsg.(map[string][]string); ok {
		return Response{
			"success": false,
			"errors":  errorMsg,
			"message": "Your request has been failed to process",
		}
	}

	if _, ok := errorMsg.(error); ok {
		return Response{
			"errors":  make(map[string][]string),
			"success": false,
			"message": errorMsg.(error).Error(),
		}
	}

	return Response{
		"errors":  make(map[string][]string),
		"success": false,
		"message": "Your request has been failed to process",
	}
}

func ErrorsWithMessage(errors map[string][]string, message string, data any) Response {
	if message == "" {
		message = "Your request has been failed to process"
	}

	if data != nil {
		return Response{
			"errors":  errors,
			"success": false,
			"message": message,
			"data":    data,
		}
	} else {
		return Response{
			"errors":  errors,
			"success": false,
			"message": message,
		}
	}
}
