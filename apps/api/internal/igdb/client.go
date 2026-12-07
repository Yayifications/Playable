package igdb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	tokenURL = "https://id.twitch.tv/oauth2/token"
	apiURL   = "https://api.igdb.com/v4"
)

type Client struct {
	clientID     string
	clientSecret string
	httpClient   *http.Client

	mu          sync.Mutex
	accessToken string
	expiresAt   time.Time
	lastRequest time.Time
}

type PopularityPrimitive struct {
	GameID int64   `json:"game_id"`
	Value  float64 `json:"value"`
}

type Image struct {
	ID      int64  `json:"id"`
	ImageID string `json:"image_id"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
}

type Platform struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Abbreviation string `json:"abbreviation"`
}

type Company struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type InvolvedCompany struct {
	Developer bool    `json:"developer"`
	Publisher bool    `json:"publisher"`
	Company   Company `json:"company"`
}

type AlternativeName struct {
	Name string `json:"name"`
}

type GameType struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

type Game struct {
	ID                int64             `json:"id"`
	Name              string            `json:"name"`
	Slug              string            `json:"slug"`
	Summary           string            `json:"summary"`
	Storyline         string            `json:"storyline"`
	FirstReleaseDate  int64             `json:"first_release_date"`
	UpdatedAt         int64             `json:"updated_at"`
	Checksum          string            `json:"checksum"`
	URL               string            `json:"url"`
	GameType          GameType          `json:"game_type"`
	AlternativeNames  []AlternativeName `json:"alternative_names"`
	Cover             Image             `json:"cover"`
	Screenshots       []Image           `json:"screenshots"`
	Platforms         []Platform        `json:"platforms"`
	InvolvedCompanies []InvolvedCompany `json:"involved_companies"`
}

type CatalogPage struct {
	Games         []Game
	ResponseBytes int64
}

func New(clientID, clientSecret string) (*Client, error) {
	if strings.TrimSpace(clientID) == "" || strings.TrimSpace(clientSecret) == "" {
		return nil, fmt.Errorf("IGDB_CLIENT_ID and IGDB_CLIENT_SECRET are required")
	}
	return &Client{
		clientID: strings.TrimSpace(clientID), clientSecret: strings.TrimSpace(clientSecret),
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}, nil
}

func (client *Client) FetchPopularGames(ctx context.Context, limit int) ([]Game, error) {
	if limit < 1 || limit > 500 {
		return nil, fmt.Errorf("limit must be between 1 and 500")
	}
	candidateLimit := limit * 3
	if candidateLimit > 500 {
		candidateLimit = 500
	}
	var popularity []PopularityPrimitive
	query := fmt.Sprintf("fields game_id,value; where popularity_type = 1; sort value desc; limit %d;", candidateLimit)
	if _, err := client.post(ctx, "/popularity_primitives", query, &popularity); err != nil {
		return nil, fmt.Errorf("fetch popular game ids: %w", err)
	}

	rank := make(map[int64]int, len(popularity))
	ids := make([]int64, 0, len(popularity))
	for index, item := range popularity {
		if _, exists := rank[item.GameID]; exists {
			continue
		}
		rank[item.GameID] = index
		ids = append(ids, item.GameID)
	}

	games := make([]Game, 0, limit)
	for start := 0; start < len(ids) && len(games) < limit; start += 100 {
		end := start + 100
		if end > len(ids) {
			end = len(ids)
		}
		parts := make([]string, 0, end-start)
		for _, id := range ids[start:end] {
			parts = append(parts, strconv.FormatInt(id, 10))
		}
		body := "fields id,name,slug,summary,storyline,first_release_date,updated_at,checksum,url," +
			"game_type.id,game_type.type,alternative_names.name,cover.image_id,cover.width,cover.height," +
			"screenshots.image_id,screenshots.width,screenshots.height,platforms.id,platforms.name,platforms.abbreviation," +
			"involved_companies.developer,involved_companies.publisher,involved_companies.company.id,involved_companies.company.name; " +
			"where id = (" + strings.Join(parts, ",") + "); limit 100;"
		var batch []Game
		if _, err := client.post(ctx, "/games", body, &batch); err != nil {
			return nil, fmt.Errorf("fetch game batch: %w", err)
		}
		ordered := make([]Game, 0, len(batch))
		for _, id := range ids[start:end] {
			for _, item := range batch {
				if item.ID == id {
					ordered = append(ordered, item)
					break
				}
			}
		}
		for _, item := range ordered {
			if publishable(item) {
				games = append(games, item)
				if len(games) == limit {
					break
				}
			}
		}
	}
	return games, nil
}

func (client *Client) FetchCatalogPage(ctx context.Context, segment string, offset, limit int, now time.Time) (CatalogPage, error) {
	body, err := catalogQuery(segment, offset, limit, now)
	if err != nil {
		return CatalogPage{}, err
	}
	var games []Game
	responseBytes, err := client.post(ctx, "/games", body, &games)
	if err != nil {
		return CatalogPage{}, err
	}
	return CatalogPage{Games: games, ResponseBytes: responseBytes}, nil
}

func (client *Client) FetchRecentReleasePage(ctx context.Context, since, until time.Time, offset, limit int) (CatalogPage, error) {
	body, err := recentReleaseQuery(since, until, offset, limit)
	if err != nil {
		return CatalogPage{}, err
	}
	var games []Game
	responseBytes, err := client.post(ctx, "/games", body, &games)
	if err != nil {
		return CatalogPage{}, err
	}
	return CatalogPage{Games: games, ResponseBytes: responseBytes}, nil
}

func recentReleaseQuery(since, until time.Time, offset, limit int) (string, error) {
	if !since.Before(until) {
		return "", fmt.Errorf("recent release start must be before end")
	}
	if offset < 0 {
		return "", fmt.Errorf("offset must not be negative")
	}
	if limit < 1 || limit > 500 {
		return "", fmt.Errorf("limit must be between 1 and 500")
	}
	filters := []string{
		"game_type = (0,8,9,10,11)",
		"version_parent = null",
		"summary != null",
		"cover != null",
		fmt.Sprintf("first_release_date >= %d", since.UTC().Unix()),
		fmt.Sprintf("first_release_date <= %d", until.UTC().Unix()),
	}
	body := "fields id,name,slug,summary,storyline,first_release_date,updated_at,checksum,url," +
		"game_type.id,game_type.type,alternative_names.name,cover.image_id,cover.width,cover.height," +
		"screenshots.image_id,screenshots.width,screenshots.height,platforms.id,platforms.name,platforms.abbreviation," +
		"involved_companies.developer,involved_companies.publisher,involved_companies.company.id,involved_companies.company.name; " +
		"where " + strings.Join(filters, " & ") + "; " +
		"sort updated_at desc; " +
		fmt.Sprintf("limit %d; offset %d;", limit, offset)
	return body, nil
}

func catalogQuery(segment string, offset, limit int, now time.Time) (string, error) {
	if offset < 0 {
		return "", fmt.Errorf("offset must not be negative")
	}
	if limit < 1 || limit > 500 {
		return "", fmt.Errorf("limit must be between 1 and 500")
	}

	filters := []string{
		"game_type = (0,8,9,10,11)",
		"version_parent = null",
		"summary != null",
		"first_release_date != null",
		"cover != null",
	}
	switch segment {
	case "recent":
		filters = append(filters,
			fmt.Sprintf("first_release_date >= %d", time.Date(now.Year()-3, time.January, 1, 0, 0, 0, 0, time.UTC).Unix()),
			fmt.Sprintf("first_release_date <= %d", now.Unix()),
		)
	case "classic":
		filters = append(filters, fmt.Sprintf("first_release_date < %d", time.Date(now.Year()-10, time.January, 1, 0, 0, 0, 0, time.UTC).Unix()))
	case "popular":
	default:
		return "", fmt.Errorf("unknown catalog segment %q", segment)
	}

	body := "fields id,name,slug,summary,storyline,first_release_date,updated_at,checksum,url," +
		"game_type.id,game_type.type,alternative_names.name,cover.image_id,cover.width,cover.height," +
		"screenshots.image_id,screenshots.width,screenshots.height,platforms.id,platforms.name,platforms.abbreviation," +
		"involved_companies.developer,involved_companies.publisher,involved_companies.company.id,involved_companies.company.name; " +
		"where " + strings.Join(filters, " & ") + "; " +
		"sort total_rating_count desc; " +
		fmt.Sprintf("limit %d; offset %d;", limit, offset)
	return body, nil
}

func publishable(game Game) bool {
	if game.Name == "" || game.Summary == "" || game.FirstReleaseDate == 0 || game.Cover.ImageID == "" {
		return false
	}
	switch game.GameType.ID {
	case 0, 8, 9, 10, 11:
		return true
	default:
		return false
	}
}

func (client *Client) post(ctx context.Context, path, body string, destination any) (int64, error) {
	for attempt := 0; attempt < 2; attempt++ {
		token, err := client.token(ctx, attempt > 0)
		if err != nil {
			return 0, err
		}
		client.waitForRateLimit()
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL+path, bytes.NewBufferString(body))
		if err != nil {
			return 0, err
		}
		request.Header.Set("Accept", "application/json")
		request.Header.Set("Client-ID", client.clientID)
		request.Header.Set("Authorization", "Bearer "+token)
		response, err := client.httpClient.Do(request)
		if err != nil {
			return 0, err
		}
		data, readErr := io.ReadAll(io.LimitReader(response.Body, 32<<20))
		response.Body.Close()
		if readErr != nil {
			return 0, readErr
		}
		if response.StatusCode == http.StatusUnauthorized && attempt == 0 {
			continue
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return 0, fmt.Errorf("IGDB returned %s: %s", response.Status, strings.TrimSpace(string(data)))
		}
		if err := json.Unmarshal(data, destination); err != nil {
			return 0, fmt.Errorf("decode IGDB response: %w", err)
		}
		return int64(len(data)), nil
	}
	return 0, fmt.Errorf("IGDB authentication failed after token renewal")
}

func (client *Client) token(ctx context.Context, force bool) (string, error) {
	client.mu.Lock()
	defer client.mu.Unlock()
	if !force && client.accessToken != "" && time.Now().Add(time.Minute).Before(client.expiresAt) {
		return client.accessToken, nil
	}
	form := url.Values{
		"client_id": {client.clientID}, "client_secret": {client.clientSecret}, "grant_type": {"client_credentials"},
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := client.httpClient.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	var payload struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		io.Copy(io.Discard, response.Body)
		return "", fmt.Errorf("Twitch token endpoint returned %s", response.Status)
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return "", err
	}
	if payload.AccessToken == "" || payload.ExpiresIn <= 0 {
		return "", fmt.Errorf("Twitch token response was incomplete")
	}
	client.accessToken = payload.AccessToken
	client.expiresAt = time.Now().Add(time.Duration(payload.ExpiresIn) * time.Second)
	return client.accessToken, nil
}

func (client *Client) waitForRateLimit() {
	client.mu.Lock()
	defer client.mu.Unlock()
	if wait := 334*time.Millisecond - time.Since(client.lastRequest); wait > 0 {
		time.Sleep(wait)
	}
	client.lastRequest = time.Now()
}
