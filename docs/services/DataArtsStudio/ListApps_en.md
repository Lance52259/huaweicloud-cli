# ListApps

Query an application list.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/apps`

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
  --app_type
    optional    string    query    Application type.
  --limit
    optional    integer    query    limit.
  --name
    optional    string    query    Application name.
  --offset
    optional    integer    query    offset.
```

## Examples

1. Run `hcloud DataArtsStudio ListApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListApps --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_type": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud DataArtsStudio ListApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of apps
  apps.[N].id
    string    Application ID
  apps.[N].name
    string    Application name
  apps.[N].description
    string    Application description
  apps.[N].app_key
    string    Application key
  apps.[N].app_secret
    string    Application secret
  apps.[N].register_time
    integer    Creation time
  apps.[N].update_time
    integer    Update time
  apps.[N].create_user
    string    Creator
  apps.[N].update_user
    string    User who performs an update
  apps.[N].app_type
    string    Application type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apps": [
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
  ],
  "total": 1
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
