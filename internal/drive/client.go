package drive

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

const mimeGoogleDoc = "application/vnd.google-apps.document"

// Client wraps the Drive v3 service with helpers for md2g operations.
type Client struct {
	svc *drive.Service
}

// New creates a Drive Client using the provided authenticated HTTP client.
func New(ctx context.Context, httpClient *http.Client) (*Client, error) {
	svc, err := drive.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("creating drive service: %w", err)
	}
	return &Client{svc: svc}, nil
}

// folderQuery builds the Drive Files.list query string for finding a folder by
// name. Single quotes in the name are escaped per Drive query syntax.
func folderQuery(folderName string) string {
	escaped := strings.ReplaceAll(folderName, `'`, `\'`)
	return fmt.Sprintf(
		"mimeType='application/vnd.google-apps.folder' and name='%s' and trashed=false",
		escaped,
	)
}

// FindFolder returns the Drive file ID of the first folder whose name matches
// folderName and is visible to the authenticated user. Returns an error if not found.
func (c *Client) FindFolder(ctx context.Context, folderName string) (string, error) {
	q := folderQuery(folderName)
	res, err := c.svc.Files.List().
		Q(q).
		Fields("files(id, name)").
		PageSize(1).
		Context(ctx).
		Do()
	if err != nil {
		return "", fmt.Errorf("listing folders: %w", err)
	}
	if len(res.Files) == 0 {
		return "", fmt.Errorf("folder %q not found in Google Drive", folderName)
	}
	return res.Files[0].Id, nil
}

// CreateDoc uploads htmlContent as a new Google Doc inside the given parent folder.
// The document title is set to name (the filename stem, without extension).
// Returns the new file's Drive ID.
func (c *Client) CreateDoc(ctx context.Context, folderID, name, htmlContent string) (string, error) {
	meta := &drive.File{
		Name:     name,
		MimeType: mimeGoogleDoc,
		Parents:  []string{folderID},
	}
	res, err := c.svc.Files.Create(meta).
		Media(strings.NewReader(htmlContent), googleapi.ContentType("text/html")).
		Fields("id").
		Context(ctx).
		Do()
	if err != nil {
		return "", fmt.Errorf("creating doc %q: %w", name, err)
	}
	return res.Id, nil
}

// UpdateDoc replaces the content of an existing Google Doc (identified by fileID)
// with htmlContent, preserving the file's ID and share links.
func (c *Client) UpdateDoc(ctx context.Context, fileID, htmlContent string) error {
	_, err := c.svc.Files.Update(fileID, &drive.File{}).
		Media(strings.NewReader(htmlContent), googleapi.ContentType("text/html")).
		Context(ctx).
		Do()
	if err != nil {
		return fmt.Errorf("updating doc %q: %w", fileID, err)
	}
	return nil
}
