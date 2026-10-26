# SendEmail

Resends an email.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/users/{{user_id}}/resend-email`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --user_id
    required    string    path    User ID.
  --phone_template_id
    optional    string    body    SMS template ID.
  --template_id
    optional    string    body    Email template ID.
```

## Examples

```bash
hcloud Workspace SendEmail --cli-profile=profileName --project_id=value --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
