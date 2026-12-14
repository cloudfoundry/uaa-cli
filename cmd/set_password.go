package cmd

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"code.cloudfoundry.org/uaa-cli/cli"
	"code.cloudfoundry.org/uaa-cli/config"
	"code.cloudfoundry.org/uaa-cli/utils"
	"github.com/cloudfoundry-community/go-uaa"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh/terminal"
)

func SetPasswordCmd(api *uaa.API, username, origin, attributes, password, zoneID string) error {
	user, err := api.GetUserByUsername(username, origin, attributes)
	if err != nil {
		return err
	}

	err = setPasswordByID(api, user.ID, password, zoneID)
	if err != nil {
		return err
	}

	log.Infof("Password for user %v successfully set.", utils.Emphasize(user.Username))
	return nil
}

// setPasswordByID makes a PUT request to /Users/{id}/password with {"password": "newpassword"}
func setPasswordByID(api *uaa.API, userID, password, zoneID string) error {
	path := fmt.Sprintf("/Users/%s/password", userID)
	data, err := json.Marshal(map[string]string{"password": password})
	if err != nil {
		return err
	}

	headers := []string{"Content-Type: application/json"}
	if zoneID != "" {
		headers = append(headers, fmt.Sprintf("X-Identity-Zone-Id: %s", zoneID))
	}

	_, resBody, status, err := api.Curl(path, "PUT", string(data), headers)
	if err != nil {
		return err
	}

	if status >= 400 {
		return fmt.Errorf("set password failed with status %d: %s", status, resBody)
	}

	return nil
}

func SetPasswordValidations(cfg config.Config, args []string) error {
	if err := cli.EnsureContextInConfig(cfg); err != nil {
		return err
	}

	if len(args) == 0 {
		return errors.New("The positional argument USERNAME must be specified.")
	}

	return nil
}

var passwordStdin bool

var setPasswordCmd = &cobra.Command{
	Use:   "set-password USERNAME",
	Short: "Set password for a user (admin)",
	PreRun: func(cmd *cobra.Command, args []string) {
		cli.NotifyValidationErrors(SetPasswordValidations(GetSavedConfig(), args), cmd, log)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := GetSavedConfig()

		password := userPassword
		switch {
		case passwordStdin:
			input := cmd.InOrStdin()
			if file, ok := input.(*os.File); ok && terminal.IsTerminal(int(file.Fd())) {
				return errors.New("--password-stdin requires piped or redirected input")
			}
			line, err := bufio.NewReader(input).ReadString('\n')
			if err != nil && err != io.EOF {
				return fmt.Errorf("could not read password from stdin: %w", err)
			}
			password = strings.TrimSuffix(strings.TrimSuffix(line, "\r\n"), "\n")
			if password == "" {
				return errors.New("no password was provided on stdin")
			}
		case password == "":
			secret := cli.InteractiveSecret{Prompt: "New password"}
			var err error
			password, err = secret.Get()
			if err != nil {
				cli.NotifyErrorsWithRetry(errors.New("Could not read password interactively. Use --password or --password-stdin instead."), log, cfg)
				return nil
			}
			if password == "" {
				cli.NotifyErrorsWithRetry(errors.New("Password must be specified with --password or --password-stdin, or entered when prompted."), log, cfg)
				return nil
			}
		}

		if zoneSubdomain == "" {
			zoneSubdomain = cfg.ZoneSubdomain
		}

		token := cfg.GetActiveContext().Token
		api, err := uaa.New(
			cfg.GetActiveTarget().BaseUrl,
			uaa.WithToken(&token),
			uaa.WithZoneID(zoneSubdomain),
			uaa.WithSkipSSLValidation(cfg.GetActiveTarget().SkipSSLValidation),
			uaa.WithVerbosity(verbose),
		)
		if err != nil {
			cli.NotifyErrorsWithRetry(err, log, GetSavedConfig())
			return nil
		}

		err = SetPasswordCmd(api, args[0], origin, attributes, password, zoneSubdomain)
		cli.NotifyErrorsWithRetry(err, log, GetSavedConfig())
		return nil
	},
}

func init() {
	RootCmd.AddCommand(setPasswordCmd)
	setPasswordCmd.Annotations = make(map[string]string)
	setPasswordCmd.Annotations[USER_CRUD_CATEGORY] = "true"

	setPasswordCmd.Flags().StringVarP(&userPassword, "password", "p", "", "new password for the user")
	setPasswordCmd.Flags().BoolVar(&passwordStdin, "password-stdin", false, "read the new password from piped or redirected standard input")
	setPasswordCmd.MarkFlagsMutuallyExclusive("password", "password-stdin")
	setPasswordCmd.Flags().StringVarP(&zoneSubdomain, "zone", "z", "", "the identity zone subdomain in which to set the password")
	setPasswordCmd.Flags().StringVarP(&origin, "origin", "o", "", "the identity provider in which to search. Examples: uaa, ldap, etc.")
}
