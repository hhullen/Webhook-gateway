package authservice

type Client struct {
}

func NewClient() *Client {
	return &Client{}
}

func (c *Client) VerifyAuthToken(authTocken string) (bool, error) {
	return true, nil
}

func (c *Client) Close() error {
	return nil
}
