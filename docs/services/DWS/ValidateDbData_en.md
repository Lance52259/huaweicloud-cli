# ValidateDbData

Pass in schema or table list data and return the existing data list.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/clusters/{{cluster_id}}/{{database}}/validate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    cluster_id
  --database
    required    string    path    database
  --data.[N]
    required    array<string>    body    Schema or table list.
  --type
    required    string    body    **Parameter Description**:
    Type.
    **Value Range**:
    - schema
    - table
```

## Examples

1. Run `hcloud DWS ValidateDbData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ValidateDbData --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "data": [
      {}
    ],
    "type": "value"
  },
  "path": {
    "cluster_id": "value",
    "database": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS ValidateDbData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Parameter Description**:
    Total number of validation results.
    **Default Value**:
    N/A.
  success
    integer    **Parameter Description**:
    Number of validation success results.
    **Default Value**:
    N/A.
  failure
    integer    **Parameter Description**:
    Number of validation failure results.
    **Default Value**:
    N/A.
  type
    string    **Parameter Description**:
    Validation data type.
    **Default Value**:
    schema、table
  data.[N]
    array<string>    **Parameter Description**:
    Validation success result data.
    **Default Value**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    "public",
    "pk"
  ],
  "failure": 1,
  "success": 2,
  "total": 3,
  "type": "schema"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
