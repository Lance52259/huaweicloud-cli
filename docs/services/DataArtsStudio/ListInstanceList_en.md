# ListInstanceList

This API is used to query instances for API operations (Exclusive Edition).

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/apis/{{api_id}}/instances`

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
  --api_id
    required    string    path    API ID.
  --action
    required    string    query    API operation.
  --app_id
    optional    string    query    App ID, which is used to determine the optional instance of the authorized app.
  --check_debug
    optional    boolean    query    Verify the API debugging status.
  --check_status
    optional    boolean    query    Verify the API status.
  --limit
    optional    integer    query    limit.
  --offset
    optional    integer    query    offset.
  --show_all
    optional    boolean    query    All instances (including instances on which the current operation cannot be performed) are displayed.
```

## Examples

1. Run `hcloud DataArtsStudio ListInstanceList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListInstanceList --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "api_id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "app_id": "value",
    "check_debug": true,
    "check_status": true,
    "limit": 1,
    "offset": 1,
    "show_all": true
  }
}
```

```bash
hcloud DataArtsStudio ListInstanceList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].instance_id
    string    Cluster ID
  instances.[N].instance_type
    string    Cluster type
  instances.[N].name
    string    Cluster name
  instances.[N].action
    string    API operation
  instances.[N].result
    boolean    Verification result
  instances.[N].cause
    string    Verification failure cause
  instances.[N].api_status
    string    API status
  instances.[N].api_debug
    string    API debugging status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "action": "PUBLISH",
      "api_debug": "API_DEBUG_WAITING",
      "api_status": "API_STATUS_CREATED",
      "cause": "API_STATUS_ERROR",
      "instance_id": "c2e27497562ed193583378e052248003",
      "instance_type": "DLM",
      "name": "cluster_test_001",
      "result": false
    }
  ]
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
