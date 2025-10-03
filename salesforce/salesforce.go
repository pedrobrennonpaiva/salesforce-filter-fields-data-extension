package salesforce

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/go-resty/resty/v2"
)

type SalesforceClient struct {
	cfg        Config
	authClient *resty.Client
	restClient *resty.Client
	token      string
	expireAt   time.Time
}

func NewSalesforceClient(cfg Config) *SalesforceClient {
	auth := resty.New().
		SetBaseURL(cfg.AuthBaseUrl).
		SetHeader("Content-Type", "application/json")

	client := resty.New().
		SetBaseURL(cfg.RestBaseUrl).
		SetHeader("Content-Type", "application/json")

	return &SalesforceClient{
		cfg:        cfg,
		authClient: auth,
		restClient: client,
		expireAt:   time.Now().Add(-1 * time.Second),
	}
}

func (s *SalesforceClient) GetAllDataExtensions(ctx context.Context) ([]DataExtension, error) {
	accessToken, err := s.getAccessToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	searchChars := "0123456789abcdefghijklmnopqrstuvwxyz"
	totalChars := len(searchChars)

	charChan := make(chan rune, totalChars)
	resultChan := make(chan []DataExtension, totalChars)

	const numWorkers = 10

	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for char := range charChan {
				charResults := s.searchByCharacter(ctx, accessToken, char)
				if len(charResults) > 0 {

					deCount := 0
					for _, item := range charResults {
						if strings.Contains(item.PartnerApiObjectTypeName, "DataExtension") {
							deCount++
						}
					}
				}
				resultChan <- charResults
			}
		}(i)
	}

	for _, char := range searchChars {
		charChan <- char
	}
	close(charChan)

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	var allDataExtensions []DataExtension
	processedKeys := make(map[string]bool)
	resultsReceived := 0

	for charResults := range resultChan {
		resultsReceived++

		for _, item := range charResults {
			if strings.Contains(item.PartnerApiObjectTypeName, "DataExtension") {
				if !processedKeys[item.Key] {
					processedKeys[item.Key] = true
					allDataExtensions = append(allDataExtensions, item)
				}
			}
		}
	}

	return allDataExtensions, nil
}

func (s *SalesforceClient) searchByCharacter(ctx context.Context, accessToken string, char rune) []DataExtension {
	var charResults []DataExtension
	page := 1
	pageSize := 100

	for {
		res, err := s.restClient.R().
			SetContext(ctx).
			SetHeader("Authorization", "Bearer "+accessToken).
			SetQueryParam("$search", string(char)).
			SetQueryParam("$page", fmt.Sprintf("%d", page)).
			SetQueryParam("$pagesize", fmt.Sprintf("%d", pageSize)).
			SetResult(&DataExtensionResponse{}).
			Get("data/v1/customobjects")

		if err != nil {
			fmt.Printf("Error searching character %c page %d: %v\n", char, page, err)
			break
		}

		if res.StatusCode() < 200 || res.StatusCode() >= 300 {
			fmt.Printf("API error for character %c page %d: %s\n", char, page, res.String())
			break
		}

		response := res.Result().(*DataExtensionResponse)
		charResults = append(charResults, response.Items...)

		if len(response.Items) < pageSize {
			break
		}
		page++

		time.Sleep(75 * time.Millisecond)
	}

	return charResults
}

func (s *SalesforceClient) GetDataExtensionFields(ctx context.Context, id string) ([]DataExtensionField, error) {
	accessToken, err := s.getAccessToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	res, err := s.restClient.R().
		SetContext(ctx).
		SetHeader("Authorization", "Bearer "+accessToken).
		SetPathParam("id", id).
		SetResult(&DataExtensionFieldsResponse{}).
		Get("data/v1/customobjects/{id}/fields")

	if err != nil {
		return nil, fmt.Errorf("failed to get data extension fields: %w", err)
	}

	if res.StatusCode() < 200 || res.StatusCode() >= 300 {
		return nil, fmt.Errorf("failed to get data extension fields for ID %s: %s", id, res.String())
	}

	response := res.Result().(*DataExtensionFieldsResponse)
	return response.Fields, nil
}

func (s *SalesforceClient) tokenIsExpired() bool {
	return time.Now().After(s.expireAt)
}

func (s *SalesforceClient) refreshToken(ctx context.Context) error {
	payload := TokenPayload{
		ClientID:     s.cfg.ClientId,
		ClientSecret: s.cfg.ClientSecret,
		GrantType:    "client_credentials",
		AccountID:    s.cfg.AccountId,
	}

	resp, err := s.authClient.R().SetContext(ctx).
		SetBody(payload).
		SetResult(&TokenResponse{}).
		Post("/v2/token")
	if err != nil {
		return fmt.Errorf("salesforce request token failed (code: %d - %s) : %w", resp.StatusCode(), resp.String(), err)
	}

	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		return errors.New("failed to fetch token : " + resp.String())
	}

	rs := resp.Result().(*TokenResponse)

	s.expireAt = time.Now().Add(time.Duration(rs.ExpiresIn) * time.Second)
	s.token = rs.AccessToken

	return nil
}

func (s *SalesforceClient) getAccessToken(ctx context.Context) (string, error) {
	if s.tokenIsExpired() {
		if err := s.refreshToken(ctx); err != nil {
			return "", err
		}
	}

	return s.token, nil
}

type Config struct {
	AuthBaseUrl  string
	RestBaseUrl  string
	AccountId    string
	ClientId     string
	ClientSecret string
}

type TokenPayload struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	GrantType    string `json:"grant_type"`
	AccountID    string `json:"account_id"`
}

type TokenResponse struct {
	AccessToken     string `json:"access_token"`
	TokenType       string `json:"token_type"`
	ExpiresIn       int    `json:"expires_in"`
	Scope           string `json:"scope"`
	SoapInstanceURL string `json:"soap_instance_url"`
	RestInstanceURL string `json:"rest_instance_url"`
}

// Structs para Data Extensions
type DataExtension struct {
	ID                       string `json:"id"`
	Key                      string `json:"key"`
	Name                     string `json:"name"`
	Description              string `json:"description"`
	IsSendable               bool   `json:"isSendable"`
	IsTestable               bool   `json:"isTestable"`
	SendableFieldKey         string `json:"sendableFieldKey"`
	CreatedDate              string `json:"createdDate"`
	ModifiedDate             string `json:"modifiedDate"`
	PartnerApiObjectTypeName string `json:"partnerApiObjectTypeName"`
}

type DataExtensionResponse struct {
	Count int             `json:"count"`
	Page  int             `json:"page"`
	Items []DataExtension `json:"items"`
}

type DataExtensionField struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Type            string `json:"type"`
	MaskType        string `json:"maskType"`
	StorageType     string `json:"storageType"`
	Length          int    `json:"length"`
	Scale           int    `json:"scale"`
	Description     string `json:"description"`
	Ordinal         int    `json:"ordinal"`
	IsNullable      bool   `json:"isNullable"`
	IsPrimaryKey    bool   `json:"isPrimaryKey"`
	IsTemplateField bool   `json:"isTemplateField"`
	IsInheritable   bool   `json:"isInheritable"`
	IsOverridable   bool   `json:"isOverridable"`
	IsHidden        bool   `json:"isHidden"`
	IsReadOnly      bool   `json:"isReadOnly"`
	MustOverride    bool   `json:"mustOverride"`
}

type DataExtensionFieldsResponse struct {
	ID            string               `json:"id"`
	Fields        []DataExtensionField `json:"fields"`
	FieldCount    int                  `json:"fieldCount"`
	FieldPage     int                  `json:"fieldPage"`
	FieldPageSize int                  `json:"fieldPageSize"`
}
