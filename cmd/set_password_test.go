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
	const savedToken = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiYWRtaW4iOnRydWV9.TJVA95OrM7E2cBab30RMHrHDcEfxjoYZgeFONFh7HgQ"

	BeforeEach(func() {
		c := config.NewConfigWithServerURL(server.URL())
		ctx := config.NewContextWithToken(savedToken)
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
			VerifyHeaderKV("Authorization", "Bearer "+savedToken),
			RespondWith(http.StatusOK, fixtures.PaginatedResponse(uaa.User{Username: "testuser", ID: "abcdef", Meta: &uaa.Meta{Version: 10}})),
		))
		server.RouteToHandler("PUT", "/Users/abcdef/password", CombineHandlers(
			VerifyRequest("PUT", "/Users/abcdef/password", ""),
			VerifyHeaderKV("Authorization", "Bearer "+savedToken),
			VerifyJSON(`{"password": "newpass"}`),
			RespondWith(http.StatusOK, `{"message": "password updated"}`),
		))

		session := runCommand("set-password", "testuser", "--password", "newpass", "--verbose")

		Expect(server.ReceivedRequests()).To(HaveLen(2))
		Eventually(session).Should(Exit(0))
		Expect(string(session.Out.Contents())).To(ContainSubstring("PUT /Users/abcdef/password"))
		Expect(string(session.Out.Contents())).To(ContainSubstring("Password for user testuser successfully set."))
		for _, output := range []*Buffer{session.Out, session.Err} {
			Expect(string(output.Contents())).NotTo(ContainSubstring("newpass"))
		}
	})

	It("sets a user password with --origin", func() {
		server.RouteToHandler("GET", "/Users", CombineHandlers(
			VerifyRequest("GET", "/Users", "count=100&filter=userName+eq+%22testuser%22+and+origin+eq+%22uaa%22&startIndex=1"),
			RespondWith(http.StatusOK, fixtures.PaginatedResponse(uaa.User{Username: "testuser", ID: "abcdef", Meta: &uaa.Meta{Version: 10}})),
		))
		server.RouteToHandler("PUT", "/Users/abcdef/password", CombineHandlers(
			VerifyRequest("PUT", "/Users/abcdef/password", ""),
			VerifyJSON(`{"password": "newpass"}`),
			RespondWith(http.StatusOK, `{"message": "password updated"}`),
		))

		session := runCommand("set-password", "testuser", "--password", "newpass", "--origin", "uaa")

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
		DescribeTable("rejects a user managed by an external identity provider", func(flags []string) {
			server.RouteToHandler("GET", "/Users", RespondWith(http.StatusOK,
				fixtures.PaginatedResponse(uaa.User{Username: "testuser", ID: "abcdef", Origin: "ldap"})))

			args := append([]string{"set-password", "testuser", "--password", "newpass"}, flags...)
			session := runCommand(args...)
			Eventually(session).Should(Exit(1))
			Expect(session.Err).To(Say("cannot set a password for a user managed by origin"))
			Expect(server.ReceivedRequests()).To(HaveLen(1))
		},
			Entry("when --origin is supplied", []string{"--origin", "ldap"}),
			Entry("when the lookup finds an external user", []string{}),
		)

		It("fails without a password update when the lookup returns no user ID", func() {
			server.RouteToHandler("GET", "/Users", RespondWith(http.StatusOK,
				fixtures.PaginatedResponse(uaa.User{Username: "testuser", Origin: "uaa"})))

			session := runCommand("set-password", "testuser", "--password", "newpass")
			Eventually(session).Should(Exit(1))
			Expect(session.Err).To(Say("UAA returned a user without an ID"))
			Expect(server.ReceivedRequests()).To(HaveLen(1))
		})

		It("fails without following a redirect from the password endpoint", func() {
			server.RouteToHandler("GET", "/Users", RespondWith(http.StatusOK,
				fixtures.PaginatedResponse(uaa.User{Username: "testuser", ID: "abcdef"})))
			server.RouteToHandler("PUT", "/Users/abcdef/password", RespondWith(http.StatusFound, "redirect body",
				http.Header{"Location": []string{"/login"}}))

			session := runCommand("set-password", "testuser", "--password", "newpass")
			Eventually(session).Should(Exit(1))
			Expect(session.Err).To(Say("set password failed with status 302"))
			Expect(string(session.Err.Contents())).NotTo(ContainSubstring("redirect body"))
			Expect(string(session.Out.Contents())).NotTo(ContainSubstring("successfully set"))
			Expect(server.ReceivedRequests()).To(HaveLen(2))
		})

		It("preserves quotes in a literal username and rejects an empty result", func() {
			server.RouteToHandler("GET", "/Users", CombineHandlers(
				func(_ http.ResponseWriter, request *http.Request) {
					Expect(request.URL.Query().Get("filter")).To(Equal(`userName eq "Alex \"AJ\""`))
				},
				RespondWith(http.StatusOK, fixtures.PaginatedResponse()),
			))

			session := runCommand("set-password", `Alex "AJ"`, "--password", "newpass")
			Eventually(session).Should(Exit(1))
			Expect(session.Err).To(Say("not found"))
			Expect(server.ReceivedRequests()).To(HaveLen(1))
		})

		It("fails without updating a password when a username is ambiguous", func() {
			server.RouteToHandler("GET", "/Users", RespondWith(http.StatusOK, fixtures.PaginatedResponse(
				uaa.User{Username: "testuser", ID: "abcdef", Origin: "uaa"},
				uaa.User{Username: "testuser", ID: "defabc", Origin: "ldap"},
			)))

			session := runCommand("set-password", "testuser", "--password", "newpass")
			Eventually(session).Should(Exit(1))
			Expect(session.Err).To(Say("multiple accounts match user"))
			Expect(server.ReceivedRequests()).To(HaveLen(1))
		})

		It("displays error when password change request fails", func() {
			server.RouteToHandler("GET", "/Users", CombineHandlers(
				VerifyRequest("GET", "/Users", "count=100&filter=userName+eq+%22testuser%22&startIndex=1"),
				RespondWith(http.StatusOK, fixtures.PaginatedResponse(uaa.User{Username: "testuser", ID: "abcdef", Meta: &uaa.Meta{Version: 10}})),
			))
			server.RouteToHandler("PUT", "/Users/abcdef/password", CombineHandlers(
				VerifyRequest("PUT", "/Users/abcdef/password", ""),
				RespondWith(http.StatusBadRequest, `{"error": "invalid_password", "error_description": "Password does not meet policy requirements: weak", "extra": "private response detail"}`),
			))

			session := runCommand("set-password", "testuser", "--password", "weak")

			Eventually(session).Should(Exit(1))
			Expect(session.Err).To(Say(`Password does not meet policy requirements: \[redacted\]`))
			Expect(string(session.Err.Contents())).NotTo(ContainSubstring("private response detail"))
			Expect(string(session.Err.Contents())).NotTo(ContainSubstring("weak"))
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
