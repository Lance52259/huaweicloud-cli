# ListV2ComputeVersions

List Compute Versions。This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/computes/versions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --compute_id
    optional    string    query    **Parameter Description**: Compute resource ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --limit
    optional    integer    query    **Parameter Description**: Specifies the maximum number of items returned per page.
    **Constraints**: N/A.
    **Value Range**: 1~100。
    **Default Value**: 10。
  --offset
    optional    integer    query    **Parameter Description**: Offset, indicating to start querying from this offset.
    **Constraints**: N/A.
    **Value Range**: 0~1000000000。
    **Default Value**: 0。
  --operation_result
    optional    string    query    **Parameter Description**: Operation result, if not passed queries all status operations record。
    **Constraints**: N/A.
    **Value Range**: 
      - SUCCESS: Operation succeeded.
      - EXECUTING: Executing.
      - FAILED: Operation failed.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListV2ComputeVersions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListV2ComputeVersions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "compute_id": "value",
    "limit": 1,
    "offset": 1,
    "operation_result": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListV2ComputeVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
