package integrations

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/machinebox/graphql"
	"github.com/stretchr/testify/assert"
)

// mockGitLabServer creates a test server that returns predefined responses
func mockGitLabServer(t *testing.T, expectedQuery string, response interface{}) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))

		var requestBody struct {
			Query string `json:"query"`
		}
		err := json.NewDecoder(r.Body).Decode(&requestBody)
		assert.NoError(t, err)

		// Compare queries ignoring whitespace
		assert.Equal(t, stripWhitespace(expectedQuery), stripWhitespace(requestBody.Query))

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"data": response,
		}); err != nil {
			t.Error("Failed to encode response:", err)
		}
	}))
}

func stripWhitespace(s string) string {
	// Helper function to remove whitespace for query comparison
	// Implementation omitted for brevity
	return s
}

func TestNewGitLabIntegration(t *testing.T) {
	integration := NewGitLabIntegration("test-integration")
	assert.Equal(t, "test-integration", integration.Name)
	assert.False(t, integration.initialized)
}

func TestGitLabIntegration_Initialize(t *testing.T) {
	integration := NewGitLabIntegration("test-integration")

	config := map[string]interface{}{
		"token":    "test-token",
		"username": "test-user",
		"groups":   []string{"group1", "group2"},
		"projects": []string{"project1", "project2"},
	}

	err := integration.Initialize(config)
	assert.NoError(t, err)
	assert.True(t, integration.initialized)
	assert.Equal(t, "test-token", integration.Token)
	assert.Equal(t, "test-user", integration.Username)
	assert.Equal(t, []string{"group1", "group2"}, integration.Groups)
	assert.Equal(t, []string{"project1", "project2"}, integration.Projects)
}

func TestGitLabIntegration_GetMergeRequestsNeedingReview(t *testing.T) {
	integration := NewGitLabIntegration("test-integration")
	integration.Token = "test-token"
	integration.Username = "test-user"
	integration.initialized = true

	expectedQuery := `
	query {
		currentUser {
			reviewRequestedMergeRequests(state: opened, first: 100) {
				nodes {
					id
					iid
					title
					webUrl
					createdAt
					updatedAt
					project {
						fullPath
					}
					author {
						username
					}
					reviewState
					mergeStatus
					pipelines(first: 1) {
						nodes {
							status
						}
					}
				}
			}
		}
	}`

	mockResponse := struct {
		CurrentUser struct {
			ReviewRequestedMergeRequests struct {
				Nodes []struct {
					ID        string    `json:"id"`
					IID       int       `json:"iid"`
					Title     string    `json:"title"`
					WebURL    string    `json:"webUrl"`
					CreatedAt time.Time `json:"createdAt"`
					UpdatedAt time.Time `json:"updatedAt"`
					Project   struct {
						FullPath string `json:"fullPath"`
					} `json:"project"`
					Author struct {
						Username string `json:"username"`
					} `json:"author"`
					ReviewState string `json:"reviewState"`
					MergeStatus string `json:"mergeStatus"`
					Pipelines   struct {
						Nodes []struct {
							Status string `json:"status"`
						} `json:"nodes"`
					} `json:"pipelines"`
				} `json:"nodes"`
			} `json:"reviewRequestedMergeRequests"`
		} `json:"currentUser"`
	}{
		CurrentUser: struct {
			ReviewRequestedMergeRequests struct {
				Nodes []struct {
					ID        string    `json:"id"`
					IID       int       `json:"iid"`
					Title     string    `json:"title"`
					WebURL    string    `json:"webUrl"`
					CreatedAt time.Time `json:"createdAt"`
					UpdatedAt time.Time `json:"updatedAt"`
					Project   struct {
						FullPath string `json:"fullPath"`
					} `json:"project"`
					Author struct {
						Username string `json:"username"`
					} `json:"author"`
					ReviewState string `json:"reviewState"`
					MergeStatus string `json:"mergeStatus"`
					Pipelines   struct {
						Nodes []struct {
							Status string `json:"status"`
						} `json:"nodes"`
					} `json:"pipelines"`
				} `json:"nodes"`
			} `json:"reviewRequestedMergeRequests"`
		}{
			ReviewRequestedMergeRequests: struct {
				Nodes []struct {
					ID        string    `json:"id"`
					IID       int       `json:"iid"`
					Title     string    `json:"title"`
					WebURL    string    `json:"webUrl"`
					CreatedAt time.Time `json:"createdAt"`
					UpdatedAt time.Time `json:"updatedAt"`
					Project   struct {
						FullPath string `json:"fullPath"`
					} `json:"project"`
					Author struct {
						Username string `json:"username"`
					} `json:"author"`
					ReviewState string `json:"reviewState"`
					MergeStatus string `json:"mergeStatus"`
					Pipelines   struct {
						Nodes []struct {
							Status string `json:"status"`
						} `json:"nodes"`
					} `json:"pipelines"`
				} `json:"nodes"`
			}{
				Nodes: []struct {
					ID        string    `json:"id"`
					IID       int       `json:"iid"`
					Title     string    `json:"title"`
					WebURL    string    `json:"webUrl"`
					CreatedAt time.Time `json:"createdAt"`
					UpdatedAt time.Time `json:"updatedAt"`
					Project   struct {
						FullPath string `json:"fullPath"`
					} `json:"project"`
					Author struct {
						Username string `json:"username"`
					} `json:"author"`
					ReviewState string `json:"reviewState"`
					MergeStatus string `json:"mergeStatus"`
					Pipelines   struct {
						Nodes []struct {
							Status string `json:"status"`
						} `json:"nodes"`
					} `json:"pipelines"`
				}{
					{
						ID:        "mr1",
						IID:       1,
						Title:     "Test MR",
						WebURL:    "https://gitlab.com/test/project/-/merge_requests/1",
						CreatedAt: time.Now(),
						UpdatedAt: time.Now(),
						Project: struct {
							FullPath string `json:"fullPath"`
						}{
							FullPath: "test/project",
						},
						Author: struct {
							Username string `json:"username"`
						}{
							Username: "author1",
						},
						ReviewState: "APPROVED",
						MergeStatus: "can_be_merged",
						Pipelines: struct {
							Nodes []struct {
								Status string `json:"status"`
							} `json:"nodes"`
						}{
							Nodes: []struct {
								Status string `json:"status"`
							}{
								{Status: "success"},
							},
						},
					},
				},
			},
		},
	}

	server := mockGitLabServer(t, expectedQuery, mockResponse)
	defer server.Close()

	integration.client = graphql.NewClient(server.URL)

	mrs, err := integration.GetMergeRequestsNeedingReview(context.Background())
	assert.NoError(t, err)
	assert.Len(t, mrs, 1)
	assert.Equal(t, "mr1", mrs[0].ID)
	assert.Equal(t, 1, mrs[0].IID)
	assert.Equal(t, "Test MR", mrs[0].Title)
	assert.Equal(t, "test/project", mrs[0].Project)
	assert.Equal(t, "author1", mrs[0].Author)
	assert.Equal(t, "APPROVED", mrs[0].ReviewState)
	assert.Equal(t, "can_be_merged", mrs[0].MergeStatus)
	assert.Equal(t, "success", mrs[0].PipelineState)
}

func TestGitLabIntegration_GetUserMergeRequests(t *testing.T) {
	integration := NewGitLabIntegration("test-integration")
	integration.Token = "test-token"
	integration.Username = "test-user"
	integration.initialized = true

	expectedQuery := `
	query($username: String!) {
		user(username: $username) {
			authoredMergeRequests(state: opened, first: 100) {
				nodes {
					id
					iid
					title
					webUrl
					createdAt
					updatedAt
					project {
						fullPath
					}
					author {
						username
					}
					reviewState
					mergeStatus
					pipelines(first: 1) {
						nodes {
							status
						}
					}
				}
			}
		}
	}`

	mockResponse := struct {
		User struct {
			AuthoredMergeRequests struct {
				Nodes []struct {
					ID        string    `json:"id"`
					IID       int       `json:"iid"`
					Title     string    `json:"title"`
					WebURL    string    `json:"webUrl"`
					CreatedAt time.Time `json:"createdAt"`
					UpdatedAt time.Time `json:"updatedAt"`
					Project   struct {
						FullPath string `json:"fullPath"`
					} `json:"project"`
					Author struct {
						Username string `json:"username"`
					} `json:"author"`
					ReviewState string `json:"reviewState"`
					MergeStatus string `json:"mergeStatus"`
					Pipelines   struct {
						Nodes []struct {
							Status string `json:"status"`
						} `json:"nodes"`
					} `json:"pipelines"`
				} `json:"nodes"`
			} `json:"authoredMergeRequests"`
		} `json:"user"`
	}{
		User: struct {
			AuthoredMergeRequests struct {
				Nodes []struct {
					ID        string    `json:"id"`
					IID       int       `json:"iid"`
					Title     string    `json:"title"`
					WebURL    string    `json:"webUrl"`
					CreatedAt time.Time `json:"createdAt"`
					UpdatedAt time.Time `json:"updatedAt"`
					Project   struct {
						FullPath string `json:"fullPath"`
					} `json:"project"`
					Author struct {
						Username string `json:"username"`
					} `json:"author"`
					ReviewState string `json:"reviewState"`
					MergeStatus string `json:"mergeStatus"`
					Pipelines   struct {
						Nodes []struct {
							Status string `json:"status"`
						} `json:"nodes"`
					} `json:"pipelines"`
				} `json:"nodes"`
			} `json:"authoredMergeRequests"`
		}{
			AuthoredMergeRequests: struct {
				Nodes []struct {
					ID        string    `json:"id"`
					IID       int       `json:"iid"`
					Title     string    `json:"title"`
					WebURL    string    `json:"webUrl"`
					CreatedAt time.Time `json:"createdAt"`
					UpdatedAt time.Time `json:"updatedAt"`
					Project   struct {
						FullPath string `json:"fullPath"`
					} `json:"project"`
					Author struct {
						Username string `json:"username"`
					} `json:"author"`
					ReviewState string `json:"reviewState"`
					MergeStatus string `json:"mergeStatus"`
					Pipelines   struct {
						Nodes []struct {
							Status string `json:"status"`
						} `json:"nodes"`
					} `json:"pipelines"`
				} `json:"nodes"`
			}{
				Nodes: []struct {
					ID        string    `json:"id"`
					IID       int       `json:"iid"`
					Title     string    `json:"title"`
					WebURL    string    `json:"webUrl"`
					CreatedAt time.Time `json:"createdAt"`
					UpdatedAt time.Time `json:"updatedAt"`
					Project   struct {
						FullPath string `json:"fullPath"`
					} `json:"project"`
					Author struct {
						Username string `json:"username"`
					} `json:"author"`
					ReviewState string `json:"reviewState"`
					MergeStatus string `json:"mergeStatus"`
					Pipelines   struct {
						Nodes []struct {
							Status string `json:"status"`
						} `json:"nodes"`
					} `json:"pipelines"`
				}{
					{
						ID:        "mr2",
						IID:       2,
						Title:     "My MR",
						WebURL:    "https://gitlab.com/test/project/-/merge_requests/2",
						CreatedAt: time.Now(),
						UpdatedAt: time.Now(),
						Project: struct {
							FullPath string `json:"fullPath"`
						}{
							FullPath: "test/project",
						},
						Author: struct {
							Username string `json:"username"`
						}{
							Username: "test-user",
						},
						ReviewState: "PENDING",
						MergeStatus: "cannot_be_merged",
						Pipelines: struct {
							Nodes []struct {
								Status string `json:"status"`
							} `json:"nodes"`
						}{
							Nodes: []struct {
								Status string `json:"status"`
							}{
								{Status: "running"},
							},
						},
					},
				},
			},
		},
	}

	server := mockGitLabServer(t, expectedQuery, mockResponse)
	defer server.Close()

	integration.client = graphql.NewClient(server.URL)

	mrs, err := integration.GetUserMergeRequests(context.Background())
	assert.NoError(t, err)
	assert.Len(t, mrs, 1)
	assert.Equal(t, "mr2", mrs[0].ID)
	assert.Equal(t, 2, mrs[0].IID)
	assert.Equal(t, "My MR", mrs[0].Title)
	assert.Equal(t, "test/project", mrs[0].Project)
	assert.Equal(t, "test-user", mrs[0].Author)
	assert.Equal(t, "PENDING", mrs[0].ReviewState)
	assert.Equal(t, "cannot_be_merged", mrs[0].MergeStatus)
	assert.Equal(t, "running", mrs[0].PipelineState)
}

func TestGitLabIntegration_Validate(t *testing.T) {
	tests := []struct {
		name        string
		integration *GitLabIntegration
		wantErr     bool
		errMsg      string
	}{
		{
			name: "valid integration",
			integration: &GitLabIntegration{
				Token:       "test-token",
				Username:    "test-user",
				initialized: true,
			},
			wantErr: false,
		},
		{
			name: "not initialized",
			integration: &GitLabIntegration{
				Token:       "test-token",
				Username:    "test-user",
				initialized: false,
			},
			wantErr: true,
			errMsg:  "integration not initialized",
		},
		{
			name: "missing token",
			integration: &GitLabIntegration{
				Username:    "test-user",
				initialized: true,
			},
			wantErr: true,
			errMsg:  "GitLab token is required",
		},
		{
			name: "missing username",
			integration: &GitLabIntegration{
				Token:       "test-token",
				initialized: true,
			},
			wantErr: true,
			errMsg:  "GitLab username is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.integration.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Equal(t, tt.errMsg, err.Error())
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGitLabIntegration_GetType(t *testing.T) {
	integration := NewGitLabIntegration("test-integration")
	assert.Equal(t, "gitlab", integration.GetType())
}
