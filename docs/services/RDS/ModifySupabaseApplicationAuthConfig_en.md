# ModifySupabaseApplicationAuthConfig

Partial update: only non-empty fields are updated; omitted fields retain their original values (@JsonInclude NON_EMPTY).
When enable_github=false, github sub-fields are cleared; when enable_email_sign_up=false, smtp_config sub-fields are cleared.
Secret fields (smtp_pwd, oauth_client_secret) must be input in a controlled manner; show does not return them, so no echo overwrite.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/ai-application/{{application_id}}/supabase/auth-config`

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
  --allow_redirect_urls
    optional    string    body    Comma-separated URLs, up to 10.
  --api_external_url
    optional    string    body    -
  --email_oauth_provider.enable_email_auto_confirm
    optional    boolean    body    -
  --email_oauth_provider.enable_email_sign_up
    optional    boolean    body    -
  --email_oauth_provider.smtp_config.smtp_admin_email
    optional    string    body    -
  --email_oauth_provider.smtp_config.smtp_host
    optional    string    body    -
  --email_oauth_provider.smtp_config.smtp_max_frequency
    optional    integer    body    -
  --email_oauth_provider.smtp_config.smtp_port
    optional    integer    body    -
  --email_oauth_provider.smtp_config.smtp_pwd
    optional    string    body    Secret, controlled input, not returned by show.
  --email_oauth_provider.smtp_config.smtp_sender_name
    optional    string    body    -
  --email_oauth_provider.smtp_config.smtp_user
    optional    string    body    -
  --email_template_config.mailer_confirmation.subject
    optional    string    body    -
  --email_template_config.mailer_confirmation.url
    optional    string    body    -
  --enable_account_sign_up
    optional    boolean    body    -
  --enable_anonymous_users
    optional    boolean    body    -
  --github_oauth_provider.enable_github
    optional    boolean    body    -
  --github_oauth_provider.oauth_client_id
    optional    string    body    -
  --github_oauth_provider.oauth_client_secret
    optional    string    body    Secret, controlled input, not returned by show.
  --github_oauth_provider.redirect_uri
    optional    string    body    -
  --site_url
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ModifySupabaseApplicationAuthConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ModifySupabaseApplicationAuthConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "allow_redirect_urls": "value",
    "api_external_url": "value",
    "email_oauth_provider": {
      "enable_email_auto_confirm": true,
      "enable_email_sign_up": true,
      "smtp_config": {
        "smtp_admin_email": "value",
        "smtp_host": "value",
        "smtp_max_frequency": 1,
        "smtp_port": 1,
        "smtp_pwd": "value",
        "smtp_sender_name": "value",
        "smtp_user": "value"
      }
    },
    "email_template_config": {
      "mailer_confirmation": {
        "subject": "value",
        "url": "value"
      }
    },
    "enable_account_sign_up": true,
    "enable_anonymous_users": true,
    "github_oauth_provider": {
      "enable_github": true,
      "oauth_client_id": "value",
      "oauth_client_secret": "value",
      "redirect_uri": "value"
    },
    "site_url": "value"
  },
  "path": {
    "application_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ModifySupabaseApplicationAuthConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    -
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
