# ShowRedirectUrl

This API is used to obtain an authorization redirection URL for a Git repository.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v1/{{project_id}}/git/auths/{{repo_type}}/redirect`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --repo_type
    required    string    path    Repository type. Value: github, gitlab, or bitbucket.
  --tag
    optional    string    query    Site label. Example: ?tag=intl, which indicates an international site. This parameter is left blank by default.
```

## Examples

```bash
hcloud ServiceStage ShowRedirectUrl/v2 --cli-profile=profileName --project_id=value --repo_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  url
    string    Authorization redirection URL.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "url": "https://gitlab.com/oauth/authorize?client_id=00bc039fbc1646cc041415fd7d05c8347905c167ba2eb6133d9448a245183c17\u0026redirect_uri=https%3A%2F%2Fconsole.huaweicloud.com%2Fservicestage%2F%23%2Foauth\u0026response_type=code\u0026state=%242a%2410%24TcbdyX54Ds3w9xkxf0W1IuXqaP.CNXJ2ewQlLdRAX%2FVk0wRnOMcmK\u0026scope=user_info%20projects%20groups%20hook"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
