# ShowSupabaseApplicationAuthConfig

Query Auth config. Sensitive secrets (smtp_pwd, oauth_client_secret) are omitted in the response, not masked placeholders.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/ai-application/{{application_id}}/supabase/auth-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    -
  --application_id
    required    string    path    -
```

## Examples

```bash
hcloud RDS ShowSupabaseApplicationAuthConfig --cli-profile=profileName --project_id=value --application_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  allow_redirect_urls
    string    -
  api_external_url
    string    -
  email_oauth_provider
    string    -
  email_oauth_provider.enable_email_auto_confirm
    boolean    -
  email_oauth_provider.enable_email_sign_up
    boolean    -
  email_oauth_provider.smtp_config
    string    -
  email_oauth_provider.smtp_config.smtp_admin_email
    string    -
  email_oauth_provider.smtp_config.smtp_host
    string    -
  email_oauth_provider.smtp_config.smtp_max_frequency
    integer    -
  email_oauth_provider.smtp_config.smtp_port
    integer    -
  email_oauth_provider.smtp_config.smtp_sender_name
    string    -
  email_oauth_provider.smtp_config.smtp_user
    string    -
  email_template_config
    string    -
  email_template_config.mailer_confirmation
    string    -
  email_template_config.mailer_confirmation.subject
    string    -
  email_template_config.mailer_confirmation.url
    string    -
  enable_account_sign_up
    boolean    -
  enable_anonymous_users
    boolean    -
  github_oauth_provider
    string    -
  github_oauth_provider.enable_github
    boolean    -
  github_oauth_provider.oauth_client_id
    string    -
  github_oauth_provider.redirect_uri
    string    -
  site_url
    string    -
  updated_time
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "allow_redirect_urls": "string",
  "api_external_url": "string",
  "email_oauth_provider": {
    "enable_email_auto_confirm": true,
    "enable_email_sign_up": true,
    "smtp_config": {
      "smtp_admin_email": "string",
      "smtp_host": "string",
      "smtp_max_frequency": 0,
      "smtp_port": 0,
      "smtp_sender_name": "string",
      "smtp_user": "string"
    }
  },
  "email_template_config": {
    "mailer_confirmation": {
      "subject": "string",
      "url": "string"
    }
  },
  "enable_account_sign_up": true,
  "enable_anonymous_users": true,
  "github_oauth_provider": {
    "enable_github": true,
    "oauth_client_id": "string",
    "redirect_uri": "string"
  },
  "site_url": "string",
  "updated_time": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
