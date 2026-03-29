package cmd

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/beatinaniwa/mf-cli/internal/auth"
	"github.com/beatinaniwa/mf-cli/internal/config"
	"github.com/pkg/browser"
	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Authentication commands",
}

var (
	loginNoBrowser bool
	loginScopes    string
)

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with MoneyForward API",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		// Determine scopes.
		if err := cfg.RequireClientID(); err != nil {
			exitError(err, 1)
		}

		scopes := auth.DefaultScopes
		if envScopes := os.Getenv("MF_SCOPES"); envScopes != "" {
			scopes = strings.Split(envScopes, " ")
		} else {
			switch loginScopes {
			case "read":
				scopes = auth.DefaultScopes
			case "all":
				scopes = auth.AllScopes
			default:
				exitError(fmt.Errorf("unsupported --scopes value %q: must be \"read\" or \"all\"", loginScopes), 1)
			}
		}

		// Generate PKCE parameters.
		verifier, err := auth.GenerateCodeVerifier()
		if err != nil {
			exitError(err, 1)
		}
		challenge := auth.GenerateCodeChallenge(verifier)
		state, err := auth.GenerateState()
		if err != nil {
			exitError(err, 1)
		}

		authURL := auth.BuildAuthURL(cfg, challenge, state, scopes)

		var code string

		if loginNoBrowser {
			fmt.Fprintln(os.Stdout, "Open the following URL in your browser:")
			fmt.Fprintln(os.Stdout, authURL)
			fmt.Fprintln(os.Stdout)
			fmt.Fprint(os.Stdout, "Paste the redirect URL here: ")

			scanner := bufio.NewScanner(os.Stdin)
			if !scanner.Scan() {
				exitError(fmt.Errorf("failed to read redirect URL"), 1)
			}
			redirectURL := strings.TrimSpace(scanner.Text())
			parsed, err := url.Parse(redirectURL)
			if err != nil {
				exitError(fmt.Errorf("invalid redirect URL: %w", err), 1)
			}
			if callbackState := parsed.Query().Get("state"); callbackState != state {
				exitError(fmt.Errorf("state mismatch: expected %q, got %q", state, callbackState), 1)
			}
			code = parsed.Query().Get("code")
			if code == "" {
				exitError(fmt.Errorf("no code parameter found in redirect URL"), 1)
			}
		} else {
			codeCh, srvErr := auth.StartCallbackServerAsync(cfg.AuthPort, state)
			if srvErr != nil {
				exitError(srvErr, 1)
			}
			fmt.Fprintln(os.Stderr, "Opening browser for authentication...")
			if err := browser.OpenURL(authURL); err != nil {
				exitError(fmt.Errorf("failed to open browser: %w\nUse --no-browser flag to authenticate manually", err), 1)
			}
			res := <-codeCh
			if res.Err != nil {
				exitError(res.Err, 1)
			}
			code = res.Code
		}

		ctx := context.Background()
		token, err := auth.ExchangeCode(ctx, cfg, code, verifier)
		if err != nil {
			exitError(err, 1)
		}
		token.Scopes = scopes

		if err := auth.SaveToken(cfg, token); err != nil {
			exitError(err, 1)
		}

		fmt.Fprintln(os.Stdout, "Authentication successful.")
	},
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show authentication status",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		token, err := auth.LoadToken(cfg)
		if err != nil {
			exitError(fmt.Errorf("not logged in: %w", err), 1)
		}

		status := map[string]any{
			"expiry":  token.Expiry.Format("2006-01-02T15:04:05Z07:00"),
			"scopes":  token.Scopes,
			"valid":   !token.IsExpired(),
		}
		data, err := json.MarshalIndent(status, "", "  ")
		if err != nil {
			exitError(fmt.Errorf("marshaling status: %w", err), 1)
		}
		fmt.Fprintln(os.Stdout, string(data))
	},
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove stored authentication token",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.Load()
		if err != nil {
			exitError(err, 1)
		}

		tokenPath := auth.TokenPath(cfg)
		if err := os.Remove(tokenPath); err != nil && !os.IsNotExist(err) {
			exitError(fmt.Errorf("failed to delete token file: %w", err), 1)
		}

		fmt.Fprintln(os.Stdout, "Logged out successfully.")
	},
}

func init() {
	authLoginCmd.Flags().BoolVar(&loginNoBrowser, "no-browser", false, "print auth URL instead of opening browser")
	authLoginCmd.Flags().StringVar(&loginScopes, "scopes", "read", "scope set to request (read|all)")

	authCmd.AddCommand(authLoginCmd)
	authCmd.AddCommand(authStatusCmd)
	authCmd.AddCommand(authLogoutCmd)
	rootCmd.AddCommand(authCmd)
}
