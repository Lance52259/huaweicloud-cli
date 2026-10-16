# ListAuthorizations

This API is used to obtain a Git repository authorization list.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v1/{{project_id}}/git/auths`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ServiceStage ListAuthorizations/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  authorizations
    array    Authorization list.
  authorizations.avartar
    string    Repository Avatar.
  authorizations.create_time
    integer    Creation time.
  authorizations.name
    string    Authorization name.
  authorizations.repo_home
    string    Repository homepage.
  authorizations.repo_host
    string    Repository address.
  authorizations.repo_type
    string    Repository type. Value: github, gitlab, bitbucket, or devcloud.
  authorizations.repo_user
    string    Repository username.
  authorizations.status
    integer    Status.
  authorizations.tag
    string    Type of the authorized site. Default value: null.
  authorizations.token_type
    string    Repository authorization type.
  authorizations.update_time
    integer    Update time.
  count
    integer    Number of authorized repositories.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "authorizations": [
    {
      "avartar": "https://avatars0.githubusercontent.com/u/23520076?v=4",
      "create_time": 1562307852120,
      "name": "github-test",
      "repo_home": "https://github.com/demo",
      "repo_host": "https://api.github.com",
      "repo_type": "github",
      "repo_user": "demo",
      "status": 0,
      "tag": null,
      "token_type": "oauth",
      "update_time": 1562307852120
    },
    {
      "avartar": "https://secure.gravatar.com/avatar/985f7916770edc70a468096718d1ceec?s=80\u0026d=identicon",
      "create_time": 1561952303258,
      "name": "gitlab-acc",
      "repo_home": "https://gitlab.com/demo",
      "repo_host": "https://gitlab.com",
      "repo_type": "gitlab",
      "repo_user": "demo",
      "status": 0,
      "tag": null,
      "token_type": "personal",
      "update_time": 1561952303258
    }
  ],
  "count": 2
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
