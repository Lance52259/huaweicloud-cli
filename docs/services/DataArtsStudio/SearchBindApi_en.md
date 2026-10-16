# SearchBindApi

This API is used to query authorized APIs of an app.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/authorize/apps/{{app_id}}`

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
    required    string    path    App ID.
  --limit
    optional    integer    query    Number of records to be queried, that is, Y records to be queried.
  --offset
    optional    integer    query    Query start coordinate, that is, skipping the first X records. The value can only be 0 or an integer multiple of limit. If the requirement is not met, the value is rounded down.
```

## Examples

1. Run `hcloud DataArtsStudio SearchBindApi --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio SearchBindApi --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "app_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DataArtsStudio SearchBindApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of APIs bound to an application
  records.[N].id
    string    API ID
  records.[N].name
    string    API name
  records.[N].description
    string    API description
  records.[N].approval_time
    integer    Approval time
  records.[N].manager
    string    API reviewer
  records.[N].deadline
    integer    Expiry time
  records.[N].relationship_type
    string    Type of the API-application mapping
  records.[N].static_params.[N].para_name
    string    Static parameter name
  records.[N].static_params.[N].para_value
    string    Static parameter value
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "approval_time": 1578897421000,
      "deadline": 1580452617000,
      "description": "test api",
      "id": "2342936b7862317d0a81bfcfb657f243",
      "manager": "admin",
      "name": "testApi"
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
