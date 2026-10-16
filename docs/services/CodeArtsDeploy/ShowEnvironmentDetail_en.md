# ShowEnvironmentDetail

Querying environment details.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v1/applications/{{application_id}}/environments/{{environment_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --application_id
    required    string    path    Application ID
  --environment_id
    required    string    path    Environment ID
```

## Examples

```bash
hcloud CodeArtsDeploy ShowEnvironmentDetail --cli-profile=profileName --application_id=value --environment_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  result.id
    string    Environment ID
  result.name
    string    Environment name
  result.description
    string    Environment description
  result.os
    string    Operating system: windows|linux
  result.project_id
    string    Project ID
  result.nick_name
    string    Creator name
  result.deploy_type
    integer    Specifies the deployment type. The value can be 0 (host) or 1 (kubernetes).
  result.created_time
    string    Created time
  result.instance_count
    integer    Number of hosts in the environment
  result.created_by.user_id
    string    User ID
  result.created_by.user_name
    string    User Name
  result.permission.can_delete
    boolean    Indicates whether the user has the deletion permission.
  result.permission.can_deploy
    boolean    Indicates whether the user has the deploy permission.
  result.permission.can_edit
    boolean    Indicates whether the user has the edit permission.
  result.permission.can_manage
    boolean    Indicates whether the user has the management permission.
  result.permission.can_view
    boolean    Indicates whether the user has the view permission.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "created_by": {
      "user_id": "6baa7454109d47c192f22078fe6cda20",
      "user_name": "devcloud_devcloud_l00490255_01"
    },
    "created_time": "2023-06-20T16:53:29Z",
    "deploy_type": 0,
    "description": "",
    "id": "a0a2274acc4f482bb2ecf49f865879fa",
    "name": "casdasd",
    "nick_name": "A-B side account",
    "os": "linux",
    "permission": {
      "can_delete": true,
      "can_deploy": true,
      "can_edit": true,
      "can_manage": true,
      "can_view": true
    }
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
