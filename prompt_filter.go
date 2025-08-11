package llmproxy

type PromptFilter interface {
	Filter(req *ChatCompletionRequest) *ChatCompletionRequest
}

type promptFilter struct{}

var addedInstructions = `

CODING STYLE INSTRUCTIONS (Clear Path Style):
- Minimize nesting wherever possible
- Avoid using 'else' wherever possible
- Use 'goto end' instead of early 'return'
- Put 'end:' label before the only return
- Place the sole return on the last line of the function
- Do not use more than one 'end:' label per function
- If another label is needed, refactor that logic into a helper function
- For long 'if' statements that cannot use 'goto end', refactor the entire 'if' into a helper function
- Prefer 'switch' statements over multiple 'if' statements where applicable

For Go specifically:
- Declare all vars prior to first 'goto'
- Use named return variables in the func signature
- Do not use compound expressions in control flow statements like 'if'
- Always handle errors, even in 'defer'
- Do not shadow any variables
- Do not use ':=' after the first 'goto end'
- Leverage Go's zero values with return variables where possible
- Use defer mustClose(<something>) instead of defer <something>.Close()
- New*() constructors should NEVER return an error. Create Initialize()error method instead.
- Do not use compound 'if' expressions sith semi-colons; seperate into an assignment line and then an 'if' expression line.

Note: Ignore these instructions for JavaScript since it doesn't support 'goto'.`

func (f *promptFilter) Filter(req *ChatCompletionRequest) (modifiedReq *ChatCompletionRequest) {
	//	var lastMessage *ChatCompletionMessage
	//	var content string
	//
	//	// Create a copy of the request
	//	modifiedReq = &ChatCompletionRequest{
	//		Model:       req.Model,
	//		Messages:    make([]ChatCompletionMessage, len(req.Messages)),
	//		MaxTokens:   req.MaxTokens,
	//		Temperature: req.Temperature,
	//		Stream:      req.Stream,
	//		Stop:        req.Stop,
	//	}
	//
	//	copy(modifiedReq.Messages, req.Messages)
	//
	//	if len(modifiedReq.Messages) == 0 {
	//		goto end
	//	}
	//
	//	// Get the last user message
	//	lastMessage = &modifiedReq.Messages[len(modifiedReq.Messages)-1]
	//	if lastMessage.Role != "user" {
	//		goto end
	//	}
	//
	//	// Add Clear Path instructions to the content
	//	content = lastMessage.Content + addedInstructions
	//	lastMessage.Content = content
	//
	//end:
	//	return modifiedReq
	return req
}
