# InstallAgents

API for install Agent.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/application/v3.0/applications/{{application_id}}/agents/install`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --application_id
    required    string    path    Indicates the application ID.
  --adminPwd
    required    string    body    Indicates the admin user password.
  --port
    required    string    body    Indicates the port for login.
  --loginName
    optional    string    body    Indicates the login user.
  --loginPwd
    optional    string    body    Indicates the login user password.
  --resources.[N].bms_id
    optional    string    body    Indicates the login user password.
  --resources.[N].ecs_id
    optional    string    body    Indicates the login user.
```

## Examples

1. Run `hcloud ManageOneSCHCS InstallAgents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS InstallAgents --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "adminPwd": "value",
    "loginName": "value",
    "loginPwd": "value",
    "port": "value",
    "resources": [
      {
        "bms_id": "value",
        "ecs_id": "value"
      }
    ]
  },
  "path": {
    "application_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS InstallAgents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

No built-in error code data for this service.
