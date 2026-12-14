package cmd_test

import (
	"encoding/json"
	"net/http"
	"strings"

	"code.cloudfoundry.org/uaa-cli/config"
	"code.cloudfoundry.org/uaa-cli/fixtures"
	"github.com/cloudfoundry-community/go-uaa"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gbytes"
	. "github.com/onsi/gomega/gexec"
	. "github.com/onsi/gomega/ghttp"
)

var _ = Describe("SetPassword", func() {
	BeforeEach(func() {
		c := config.NewConfigWithServerURL(server.URL())
		ctx := config.NewContextWithToken("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWV9.TJVA95OrM7E2cBab30RMHrHDcEfxjoYZgeFONFh7HgQ")
		c.AddContext(ctx)
		Expect(config.WriteConfig(c)).Should(Succeed())
	})

	It("sets a user password", func() {
		server.RouteToHandler("GET", "/Users", CombineHandlers(
			VerifyRequest("GET", "/Users", "count=100&filter=userName+eq+%22testuser%22&startIndex=1"),
			RespondWith(http.StatusOK, fixtures.PaginatedResponse(uaa.User{Username: "testuser", ID: "abcdef", Meta: &uaa.Meta{Version: 10}})),
		))
		server.RouteToHandler("PUT", "/Users/abcdef/password", CombineHandlers(
			VerifyRequest("PUT", "/Users/abcdef/password", ""),
			VerifyJSON(`{"password": "newpass"}`),
			RespondWith(http.StatusOK, `{"message": "password updated"}`),
		))

		session := runCommand("set-password", "testuser", "--password", "newpass")

		Expect(server.ReceivedRequests()).To(HaveLen(2))
		Eventually(session).Should(Exit(0))
		Expect(session.Out).To(Say("Password for user testuser successfully set."))
	})

	DescribeTable("sets a user password from stdin", func(input, password string) {
		server.RouteToHandler("GET", "/Users", CombineHandlers(
			VerifyRequest("GET", "/Users", "count=100&filter=userName+eq+%22testuser%22&startIndex=1"),
			RespondWith(http.StatusOK, fixtures.PaginatedResponse(uaa.User{Username: "testuser", ID: "abcdef"})),
		))
		body, err := json.Marshal(map[string]string{"password": password})
		Expect(err).NotTo(HaveOccurred())
		server.RouteToHandler("PUT", "/Users/abcdef/password", CombineHandlers(
			VerifyJSON(string(body)),
			RespondWith(http.StatusOK, `{"message": "password updated"}`),
		))

		session := runCommandWithStdin(strings.NewReader(input), "set-password", "testuser", "--password-stdin")
		Eventually(session).Should(Exit(0))
		Expect(server.ReceivedRequests()).To(HaveLen(2))
		Expect(session.Out).NotTo(Say("New password"))
	},
		Entry("with a newline", "newpass\n", "newpass"),
		Entry("with CRLF and surrounding spaces", " newpass \r\n", " newpass "),
		Entry("without a newline", "newpass", "newpass"),
		Entry("with multiple lines", "newpass\nignored\n", "newpass"),
	)

	It("rejects empty stdin", func() {
		session := runCommandWithStdin(strings.NewReader(""), "set-password", "testuser", "--password-stdin")
		Eventually(session).Should(Exit(1))
		Expect(session.Err).To(Say("no password was provided on stdin"))
		Expect(server.ReceivedRequests()).To(BeEmpty())
	})

	It("rejects both password flags", func() {
		session := runCommand("set-password", "testuser", "--password-stdin", "--password", "newpass")
		Eventually(session).Should(Exit(1))
		Expect(session.Err).To(Say("none of the others can be"))
		Expect(server.ReceivedRequests()).To(BeEmpty())
	})

	It("sets a user password with --verbose", func() {
		server.RouteToHandler("GET", "/Users", CombineHandlers(
			VerifyRequest("GET", "/Users", "count=100&filter=userName+eq+%22testuser%22&startIndex=1"),
			RespondWith(http.StatusOK, fixtures.PaginatedResponse(uaa.User{Username: "testuser", ID: "abcdef", Meta: &uaa.Meta{Version: 10}})),
		))
		server.RouteToHandler("PUT", "/Users/abcdef/password", CombineHandlers(
			VerifyRequest("PUT", "/Users/abcdef/password", ""),
			VerifyJSON(`{"password": "newpass"}`),
			RespondWith(http.StatusOK, `{"message": "password updated"}`),
		))

		session := runCommand("set-password", "testuser", "--password", "newpass", "--verbose")

		Expect(server.ReceivedRequests()).To(HaveLen(2))
		Eventually(session).Should(Exit(0))
		Expect(session.Out).To(Say("Password for user testuser successfully set."))
	})

	It("sets a user password with --origin", func() {
		server.RouteToHandler("GET", "/Users", CombineHandlers(
			VerifyRequest("GET", "/Users", "count=100&filter=userName+eq+%22testuser%22+and+origin+eq+%22ldap%22&startIndex=1"),
			RespondWith(http.StatusOK, fixtures.PaginatedResponse(uaa.User{Username: "testuser", ID: "abcdef", Meta: &uaa.Meta{Version: 10}})),
		))
		server.RouteToHandler("PUT", "/Users/abcdef/password", CombineHandlers(
			VerifyRequest("PUT", "/Users/abcdef/password", ""),
			VerifyJSON(`{"password": "newpass"}`),
			RespondWith(http.StatusOK, `{"message": "password updated"}`),
		))

		session := runCommand("set-password", "testuser", "--password", "newpass", "--origin", "ldap")

		Expect(server.ReceivedRequests()).To(HaveLen(2))
		Eventually(session).Should(Exit(0))
		Expect(session.Out).To(Say("Password for user testuser successfully set."))
	})

	It("sets a user password with --zone", func() {
		server.RouteToHandler("GET", "/Users", CombineHandlers(
			VerifyRequest("GET", "/Users", "count=100&filter=userName+eq+%22testuser%22&startIndex=1"),
			VerifyHeaderKV("X-Identity-Zone-Id", "test-zone"),
			RespondWith(http.StatusOK, fixtures.PaginatedResponse(uaa.User{Username: "testuser", ID: "abcdef", Meta: &uaa.Meta{Version: 10}})),
		))
		server.RouteToHandler("PUT", "/Users/abcdef/password", CombineHandlers(
			VerifyRequest("PUT", "/Users/abcdef/password", ""),
			VerifyHeaderKV("X-Identity-Zone-Id", "test-zone"),
			VerifyJSON(`{"password": "newpass"}`),
			RespondWith(http.StatusOK, `{"message": "password updated"}`),
		))

		session := runCommand("set-password", "testuser", "--password", "newpass", "--zone", "test-zone")

		Expect(server.ReceivedRequests()).To(HaveLen(2))
		Eventually(session).Should(Exit(0))
		Expect(session.Out).To(Say("Password for user testuser successfully set."))
	})

	Describe("error conditions", func() {
		It("displays error when user not found", func() {
			server.RouteToHandler("GET", "/Users", CombineHandlers(
				VerifyRequest("GET", "/Users", "count=100&filter=userName+eq+%22nobody%22&startIndex=1"),
				RespondWith(http.StatusNotFound, `{"error": "scim_resource_not_found", "error_description": "User nobody does not exist"}`),
			))

			session := runCommand("set-password", "nobody", "--password", "newpass")

			Eventually(session).Should(Exit(1))
		})

		It("displays error when password change request fails", func() {
			server.RouteToHandler("GET", "/Users", CombineHandlers(
				VerifyRequest("GET", "/Users", "count=100&filter=userName+eq+%22testuser%22&startIndex=1"),
				RespondWith(http.StatusOK, fixtures.PaginatedResponse(uaa.User{Username: "testuser", ID: "abcdef", Meta: &uaa.Meta{Version: 10}})),
			))
			server.RouteToHandler("PUT", "/Users/abcdef/password", CombineHandlers(
				VerifyRequest("PUT", "/Users/abcdef/password", ""),
				RespondWith(http.StatusBadRequest, `{"error": "invalid_password", "error_description": "Password does not meet policy requirements"}`),
			))

			session := runCommand("set-password", "testuser", "--password", "weak")

			Eventually(session).Should(Exit(1))
			Expect(session.Err).To(Say("Password does not meet policy requirements"))
		})
	})

	Describe("validations", func() {
		It("requires a target", func() {
			config.WriteConfig(config.NewConfig())

			session := runCommand("set-password", "testuser", "--password", "newpass")

			Expect(session.Err).To(Say("You must set a target in order to use this command."))
			Expect(session).Should(Exit(1))
		})

		It("requires a context", func() {
			cfg := config.NewConfigWithServerURL(server.URL())
			config.WriteConfig(cfg)

			session := runCommand("set-password", "testuser", "--password", "newpass")

			Expect(session.Err).To(Say("You must have a token in your context to perform this command."))
			Expect(session).Should(Exit(1))
		})

		It("requires a username", func() {
			c := config.NewConfigWithServerURL(server.URL())
			ctx := config.NewContextWithToken("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWV9.TJVA95OrM7E2cBab30RMHrHDcEfxjoYZgeFONFh7HgQ")
			c.AddContext(ctx)
			config.WriteConfig(c)

			session := runCommand("set-password")

			Expect(session.Err).To(Say("The positional argument USERNAME must be specified."))
			Expect(session).Should(Exit(1))
		})

		It("fails when no password is provided and stdin is not a TTY", func() {
			c := config.NewConfigWithServerURL(server.URL())
			ctx := config.NewContextWithToken("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWV9.TJVA95OrM7E2cBab30RMHrHDcEfxjoYZgeFONFh7HgQ")
			c.AddContext(ctx)
			config.WriteConfig(c)

			// With no --password flag, the command falls back to an interactive
			// prompt, which fails immediately in this non-TTY test environment.
			session := runCommand("set-password", "testuser")

			Eventually(session).Should(Exit(1))
			Expect(session.Err).To(Say("Could not read password interactively. Use --password or --password-stdin instead."))
		})
	})
})
