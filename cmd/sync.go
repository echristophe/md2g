package cmd

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/echristophe/md2g/internal/auth"
	"github.com/echristophe/md2g/internal/drive"
	"github.com/echristophe/md2g/internal/markdown"
	"github.com/echristophe/md2g/internal/state"
)

func RunSync(ctx context.Context, args []string, clientID, clientSecret string) error {
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	folder := fs.String("folder", "", "Target folder name (or ID) in Google Drive (required)")
	profile := fs.String("profile", "default", "Named credential profile")
	dryRun := fs.Bool("dry-run", false, "Print what would be uploaded/updated without doing it")
	verbose := fs.Bool("verbose", false, "Show per-file status")

	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: md2g sync <source-dir> --folder <name> [flags]")
		fs.PrintDefaults()
	}

	if len(args) < 1 || strings.HasPrefix(args[0], "-") {
		fs.Usage()
		return fmt.Errorf("expected source directory as first argument")
	}
	sourceArg := args[0]
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *folder == "" {
		fs.Usage()
		return fmt.Errorf("--folder is required")
	}
	if clientID == "" || clientSecret == "" {
		return fmt.Errorf(
			"Google OAuth credentials not set.\n" +
				"Set MD2G_CLIENT_ID and MD2G_CLIENT_SECRET environment variables,\n" +
				"or build with: go build -ldflags \"-X main.clientID=... -X main.clientSecret=...\"",
		)
	}

	return runSync(ctx, sourceArg, *folder, *profile, *dryRun, *verbose, clientID, clientSecret)
}

func runSync(ctx context.Context, sourceDir, folder, profile string, dryRun, verbose bool, clientID, clientSecret string) error {
	// Resolve and validate source directory.
	sourceDir, err := filepath.Abs(sourceDir)
	if err != nil {
		return fmt.Errorf("resolving source directory: %w", err)
	}
	if _, err := os.Stat(sourceDir); err != nil {
		return fmt.Errorf("source directory %q: %w", sourceDir, err)
	}

	// Collect .md files.
	entries, err := os.ReadDir(sourceDir)
	if err != nil {
		return fmt.Errorf("reading directory %q: %w", sourceDir, err)
	}
	var mdFiles []string
	for _, e := range entries {
		if !e.IsDir() && strings.ToLower(filepath.Ext(e.Name())) == ".md" {
			mdFiles = append(mdFiles, e.Name())
		}
	}
	if len(mdFiles) == 0 {
		fmt.Println("No .md files found in", sourceDir)
		return nil
	}
	fmt.Printf("Found %d .md file(s) in %s\n", len(mdFiles), sourceDir)

	if dryRun {
		for _, f := range mdFiles {
			fmt.Println("  [dry-run]", f)
		}
		return nil
	}

	// Read and convert all files before authenticating so that no external
	// process (e.g. an open editor) can modify files during the auth window.
	type filePayload struct {
		filename string
		stem     string
		html     string
	}
	var payloads []filePayload
	for _, filename := range mdFiles {
		localPath := filepath.Join(sourceDir, filename)
		src, err := os.ReadFile(localPath)
		if err != nil {
			return fmt.Errorf("reading %s: %w", filename, err)
		}
		html, err := markdown.ToHTML(src)
		if err != nil {
			return fmt.Errorf("converting %s: %w", filename, err)
		}
		payloads = append(payloads, filePayload{
			filename: filename,
			stem:     strings.TrimSuffix(filename, filepath.Ext(filename)),
			html:     html,
		})
	}

	// Authenticate.
	fmt.Println("Authenticating with Google Drive...")
	httpClient, err := auth.NewHTTPClient(ctx, auth.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
	}, profile)
	if err != nil {
		return fmt.Errorf("authentication: %w", err)
	}

	// Build Drive client.
	driveClient, err := drive.New(ctx, httpClient)
	if err != nil {
		return fmt.Errorf("creating drive client: %w", err)
	}

	// Resolve target folder.
	folderID, err := driveClient.FindFolder(ctx, folder)
	if err != nil {
		return err
	}
	if verbose {
		fmt.Printf("Target Drive folder %q → ID %s\n", folder, folderID)
	}

	// Load sync state.
	syncState, err := state.Load(profile)
	if err != nil {
		return fmt.Errorf("loading sync state: %w", err)
	}

	// Process each file.
	var uploadErr bool
	for _, p := range payloads {
		entry, exists := syncState[p.filename]
		if exists {
			if err := driveClient.UpdateDoc(ctx, entry.DriveFileID, p.html); err != nil {
				fmt.Fprintf(os.Stderr, "  ERROR updating %s: %v\n", p.filename, err)
				uploadErr = true
				continue
			}
			if verbose {
				fmt.Printf("  updated  %s (ID: %s)\n", p.filename, entry.DriveFileID)
			} else {
				fmt.Printf("  updated  %s\n", p.filename)
			}
		} else {
			fileID, err := driveClient.CreateDoc(ctx, folderID, p.stem, p.html)
			if err != nil {
				fmt.Fprintf(os.Stderr, "  ERROR uploading %s: %v\n", p.filename, err)
				uploadErr = true
				continue
			}
			syncState[p.filename] = state.FileEntry{DriveFileID: fileID}
			if verbose {
				fmt.Printf("  created  %s (ID: %s)\n", p.filename, fileID)
			} else {
				fmt.Printf("  created  %s\n", p.filename)
			}
		}
	}

	// Persist updated sync state.
	if err := state.Save(profile, syncState); err != nil {
		return fmt.Errorf("saving sync state: %w", err)
	}

	if uploadErr {
		return fmt.Errorf("one or more files failed to sync")
	}
	fmt.Println("Done.")
	return nil
}
