# UpdateApp

Application update

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/service/apps/{{app_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --app_id
    required    string    path    Application ID.
  --description
    optional    string    body    App description
  --name
    optional    string    body    App name
```

## Examples

1. Run `hcloud DataArtsStudio UpdateApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateApp --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value"
  },
  "path": {
    "app_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio UpdateApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Application ID
  name
    string    Application name
  description
    string    Application description
  app_key
    string    Application key
  app_secret
    string    Application secret
  register_time
    integer    Creation time
  update_time
    integer    Update time
  create_user
    string    Creator
  update_user
    string    User who performs an update
  app_type
    string    Application type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_key": "fbbf9462bb434cb4a13ee7d2bb70c418",
  "app_secret": "c1245f01937442e098ffa6ff134cb3dc",
  "app_type": "APP",
  "create_user": "create_user",
  "description": "This is the app's description.",
  "id": "908489209a320df61607355c57c82882",
  "name": "app_test_001",
  "register_time": 1578284788000,
  "update_time": 1578284788000,
  "update_user": "update_user"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
