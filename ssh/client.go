package ssh

import (
	"fmt"
	"io"
	"net"
	"os"
	"time"

	"golang.org/x/crypto/ssh"
)

type Client struct {
	*ssh.Client
	Config *ssh.ClientConfig
}

func NewClient(host string, port int, username, password, keyFile string, timeout int) (*Client, error) {
	authMethods := make([]ssh.AuthMethod, 0)

	// 密钥认证
	if keyFile != "" {
		key, err := os.ReadFile(keyFile)
		if err != nil {
			return nil, fmt.Errorf("unable to read private key: %v", err)
		}

		signer, err := ssh.ParsePrivateKey(key)
		if err != nil {
			return nil, fmt.Errorf("unable to parse private key: %v", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	}

	// 密码认证
	if password != "" {
		authMethods = append(authMethods, ssh.Password(password))
	}

	if len(authMethods) == 0 {
		return nil, fmt.Errorf("no authentication methods provided")
	}

	config := &ssh.ClientConfig{
		User: username,
		Auth: authMethods,
		HostKeyCallback: ssh.HostKeyCallback(func(hostname string, remote net.Addr, key ssh.PublicKey) error {
			return nil // 生产环境应该验证主机密钥
		}),
		Timeout: time.Duration(timeout) * time.Second,
	}

	client, err := ssh.Dial("tcp", fmt.Sprintf("%s:%d", host, port), config)
	if err != nil {
		return nil, err
	}

	return &Client{
		Client: client,
		Config: config,
	}, nil
}

func (c *Client) ExecuteCommand(command string) (string, error) {
	session, err := c.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()

	output, err := session.CombinedOutput(command)
	if err != nil {
		return string(output), err
	}

	return string(output), nil
}

func (c *Client) ExecuteCommandWithOutput(command string) (string, error) {
	session, err := c.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()

	stdout, err := session.StdoutPipe()
	if err != nil {
		return "", err
	}

	stderr, err := session.StderrPipe()
	if err != nil {
		return "", err
	}

	if err := session.Start(command); err != nil {
		return "", err
	}

	output, _ := io.ReadAll(stdout)
	errorOutput, _ := io.ReadAll(stderr)

	err = session.Wait()
	if err != nil {
		return string(append(output, errorOutput...)), err
	}

	return string(output), nil
}

func (c *Client) Close() error {
	return c.Client.Close()
}
