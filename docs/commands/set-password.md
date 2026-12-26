# set-password

[← Command Reference](../commands.md)

Set the password for a UAA-managed user by username. Users managed by external identity providers must change their password at that provider.

## Usage

```
uaa set-password USERNAME [flags]
```

## Flags

| Flag | Short | Default | Description |
|------|-------|---------|-------------|
| `--password` | `-p` | | New password for the user |
| `--password-stdin` | | `false` | Read the new password from piped or redirected standard input |
| `--origin` | `-o` | | Identity provider in which to search. Examples: uaa, ldap, etc. |
| `--zone` | `-z` | | Identity zone ID for header-based targeting, if supported by the UAA server |

The command prompts for the password when neither password flag is supplied. Use one password flag at a time. With `--password-stdin`, the command reads the first line and preserves spaces. A file with no final newline also works.

## Global Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--verbose` | `-v` | Print HTTP debugging details |

## Examples

```bash
# Set password interactively (will prompt)
uaa set-password testuser

# Set password via command line flag
uaa set-password testuser --password newpassword123

# Pipe a password to the command
printf '%s\n' "$NEW_PASSWORD" | uaa set-password testuser --password-stdin

# Set password from a redirected file
uaa set-password testuser --password-stdin < password.txt

# Choose the UAA-managed account if the username also exists in another origin
uaa set-password testuser --password newpass --origin uaa

# Use verbose mode to see request details
uaa set-password testuser --password newpass --verbose
```

## Authentication Requirements

Use a trusted client token or an administrator token when resetting another user’s password. The token needs `scim.read` to find the user and `password.write` to reset the password.

For an identity zone, target that zone’s UAA URL and obtain a token issued by that zone. Standard UAA restricts the scopes it carries across a zone switch and does not carry `password.write`, so a header-based request with `--zone` cannot perform that reset. Omit `--zone` when using the zone’s own endpoint and token.

## See Also

- [create-user](create-user.md)
- [get-user](get-user.md)
- [activate-user](activate-user.md)
- [deactivate-user](deactivate-user.md)

---

[← Command Reference](../commands.md)
