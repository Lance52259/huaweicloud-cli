# ListAllObsObjList



- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1.0-ext/{{project_id}}/objects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --bucket
    required    string    query    -
  --prefix
    optional    string    query    -
  --type
    optional    string    query    -
```

## Examples

1. Run `hcloud MPC ListAllObsObjList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ListAllObsObjList --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "bucket": "value",
    "prefix": "value",
    "type": "value"
  }
}
```

```bash
hcloud MPC ListAllObsObjList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  objects.[N].file_name
    string    -
  objects.[N].size
    integer    -
  objects.[N].last_modified
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "objects": [
    {
      "file_name": "string",
      "last_modified": "string",
      "size": 0
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
