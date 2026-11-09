# ValidateDbData

Pass in schema or table list data and return the existing data list.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/clusters/{{cluster_id}}/{{database}}/validate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ValidateDbData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ValidateDbData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data": [
      {}
    ],
    "type": "string"
  },
  "path": {
    "cluster_id": "value",
    "database": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS ValidateDbData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
