# SwitchCpcsToken

This API is used to obtain the CPCS token using AK/SK.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dew/cpcs/token/switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    optional    string    body    -
```

## Examples

```bash
hcloud CPCS SwitchCpcsToken --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  token.app.appName
    string    Application name.
  token.app.appId
    string    Application ID.
  token.app.status
    integer    Application status.
  token.expires_at
    string    Expiration time.
  token.roles.[N].name
    string    Role name.
  token.roles.[N].id
    integer    Role ID.
  token.issued_at
    string    Issue time.
  token.user.domain.name
    string    Master account name.
  token.user.domain.id
    string    Master account ID.
  token.user.name
    string    Username.
  token.user.id
    string    User ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "token": {
    "app": {
      "appId": "1f51f268a76648d8a8897b85cb94852d",
      "appName": "1111",
      "status": 0
    },
    "expires_at": "2025-12-10T08:45:17.000000Z",
    "issued_at": "2025-12-10T08:45:17.000000Z",
    "roles": [
      {
        "id": 0,
        "name": "*"
      }
    ],
    "user": {
      "domain": {
        "id": "3bab8e245e854f68af5967c00dd43127",
        "name": "test_domain"
      },
      "id": "6c2a33b1b8474d0dbac0a24297127525",
      "name": "test"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
