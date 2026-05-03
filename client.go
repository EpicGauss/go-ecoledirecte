package ecoledirecte

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	apiBase    = "https://api.ecoledirecte.com/v3"
	apiVersion = "4.98.0"
)

var htmlTag = regexp.MustCompile(`<[^>]+>`)

// MFAError is returned when login encounters an unknown MFA question.
// Edit QCMFile to keep only the correct answer and retry.
type MFAError struct {
	Question string
	Choices  []string
	QCMFile  string
}

func (e *MFAError) Error() string {
	return fmt.Sprintf("MFA: unknown question %q — choices saved to %s, keep only the correct answer and retry", e.Question, e.QCMFile)
}

// Client is an authenticated EcoleDirecte API client.
type Client struct {
	http     *http.Client
	token    string
	gtk      string
	cn       string
	cv       string
	qcm      map[string][]string
	qcmFile  string
	students []Student
}

// New creates and authenticates a new Client.
func New(username, password string) (*Client, error) {
	jar, _ := cookiejar.New(nil)
	qcmFile := ConfigFile("qcm.json")
	c := &Client{
		http:    &http.Client{Jar: jar, Timeout: 120 * time.Second},
		qcm:     readQCM(qcmFile),
		qcmFile: qcmFile,
	}
	if err := c.login(username, password); err != nil {
		return nil, err
	}
	return c, nil
}

// ConfigFile returns the path to name, checking the current directory first,
// then ~/.ecoledirecte/.
func ConfigFile(name string) string {
	if _, err := os.Stat(name); err == nil {
		return name
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".ecoledirecte", name)
}

// LoadEnv reads KEY=VALUE pairs from filename into the process environment.
func LoadEnv(filename string) {
	f, err := os.Open(filename)
	if err != nil {
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			os.Setenv(strings.TrimSpace(k), strings.TrimSpace(v))
		}
	}
}

func readQCM(filename string) map[string][]string {
	qcm := map[string][]string{}
	data, err := os.ReadFile(filename)
	if err != nil {
		return qcm
	}
	json.Unmarshal(data, &qcm)
	return qcm
}

func writeQCM(filename string, qcm map[string][]string) {
	data, _ := json.MarshalIndent(qcm, "", "    ")
	os.WriteFile(filename, data, 0644)
}

var baseHeaders = map[string]string{
	"accept":             "application/json, text/plain, */*",
	"accept-language":    "fr-FR,fr;q=0.9",
	"connection":         "keep-alive",
	"content-type":       "application/x-www-form-urlencoded",
	"dnt":                "1",
	"origin":             "https://www.ecoledirecte.com",
	"referer":            "https://www.ecoledirecte.com/",
	"sec-ch-ua":          `"Chromium";v="134", "Not:A-Brand";v="24", "Google Chrome";v="134"`,
	"sec-ch-ua-mobile":   "?0",
	"sec-ch-ua-platform": `"Windows"`,
	"sec-fetch-dest":     "",
	"sec-fetch-mode":     "cors",
	"sec-fetch-site":     "same-site",
	"user-agent":         "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/58.0.3029.110 Safari/537.3",
}

func (c *Client) request(method, path string, params map[string]string, body string) (map[string]any, error) {
	u, _ := url.Parse(apiBase + path)
	q := u.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	var bodyReader io.Reader
	if body != "" {
		bodyReader = strings.NewReader(body)
	}

	req, err := http.NewRequest(method, u.String(), bodyReader)
	if err != nil {
		return nil, err
	}
	for k, v := range baseHeaders {
		req.Header.Set(k, v)
	}
	if c.token != "" {
		req.Header.Set("x-token", c.token)
	}
	if c.gtk != "" {
		req.Header.Set("x-gtk", c.gtk)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if t := resp.Header.Get("x-token"); t != "" {
		c.token = t
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("JSON parse error: %w (body: %s)", err, data)
	}
	return result, nil
}

func (c *Client) getGTK() error {
	c.gtk = ""
	req, _ := http.NewRequest("GET", apiBase+"/login.awp?v="+apiVersion+"&gtk=1", nil)
	for k, v := range baseHeaders {
		req.Header.Set(k, v)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)

	apiURL, _ := url.Parse(apiBase)
	for _, cookie := range c.http.Jar.Cookies(apiURL) {
		if cookie.Name == "GTK" {
			c.gtk = cookie.Value
			return nil
		}
	}
	return fmt.Errorf("GTK cookie not found")
}

func (c *Client) login(username, password string) error {
	if err := c.getGTK(); err != nil {
		return fmt.Errorf("GTK: %w", err)
	}

	payload := fmt.Sprintf(`data={"identifiant":"%s", "motdepasse":"%s", "isRelogin": false}`,
		encodeString(username), encodeString(password))

	result, err := c.request("POST", "/login.awp", map[string]string{"v": apiVersion}, payload)
	if err != nil {
		return err
	}

	code := int(result["code"].(float64))
	if code == 200 {
		c.parseLoginResponse(result)
		return nil
	}
	if code != 250 {
		return fmt.Errorf("login failed with code %d", code)
	}

	if err := c.handleMFA(); err != nil {
		return err
	}

	if err := c.getGTK(); err != nil {
		return fmt.Errorf("GTK (post-MFA): %w", err)
	}
	payload = fmt.Sprintf(
		`data={"identifiant":"%s", "motdepasse":"%s", "isRelogin": false, "cn":"%s", "cv":"%s", "uuid": "", "fa": [{"cn": "%s", "cv": "%s"}]}`,
		encodeString(username), encodeString(password), c.cn, c.cv, c.cn, c.cv,
	)
	result, err = c.request("POST", "/login.awp", map[string]string{"v": apiVersion}, payload)
	if err != nil {
		return err
	}
	if code = int(result["code"].(float64)); code != 200 {
		return fmt.Errorf("login (post-MFA) failed with code %d", code)
	}
	c.parseLoginResponse(result)
	return nil
}

func (c *Client) handleMFA() error {
	for attempt := 0; attempt < 2; attempt++ {
		result, err := c.request("POST", "/connexion/doubleauth.awp",
			map[string]string{"verbe": "get", "v": apiVersion}, "data={}")
		if err != nil {
			return err
		}
		data := result["data"].(map[string]any)

		questionBytes, _ := base64.StdEncoding.DecodeString(data["question"].(string))
		question := string(questionBytes)

		answers := c.qcm[question]
		if len(answers) != 1 {
			var choices []string
			for _, p := range data["propositions"].([]any) {
				b, _ := base64.StdEncoding.DecodeString(p.(string))
				choices = append(choices, string(b))
			}
			c.qcm[question] = choices
			writeQCM(c.qcmFile, c.qcm)
			return &MFAError{Question: question, Choices: choices, QCMFile: c.qcmFile}
		}

		answerB64 := base64.StdEncoding.EncodeToString([]byte(answers[0]))
		resp, err := c.request("POST", "/connexion/doubleauth.awp",
			map[string]string{"verbe": "post", "v": apiVersion},
			fmt.Sprintf(`data={"choix": "%s"}`, answerB64))
		if err != nil {
			return err
		}

		if respData, ok := resp["data"].(map[string]any); ok {
			c.cn = respData["cn"].(string)
			c.cv = respData["cv"].(string)
			return nil
		}
	}
	return fmt.Errorf("MFA failed after 2 attempts")
}

func encodeString(s string) string {
	s = strings.ReplaceAll(s, "%", "%25")
	s = strings.ReplaceAll(s, "&", "%26")
	s = strings.ReplaceAll(s, "+", "%2B")
	s = strings.ReplaceAll(s, "\\", "\\\\\\")
	s = strings.ReplaceAll(s, "\\\\", "\\\\\\\\")
	return s
}

func decodeContenu(b64 string) string {
	if b64 == "" {
		return ""
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(htmlTag.ReplaceAllString(string(raw), ""))
}

func strField(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}
