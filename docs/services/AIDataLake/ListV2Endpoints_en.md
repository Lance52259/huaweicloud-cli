# ListV2Endpoints

List Endpoints under workspaces list. Users can use this API to list endpoints under the specified workspace list, supporting filtering by name, ID, etc., supports pagination. This API is synchronous.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/endpoints`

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
  --engine_types.[N]
    optional    array<string>    query    **Parameter Description**: Endpoint engine type list.
    **Constraints**: N/A.
    **Value Range**: 
      - AuraJob: AuraJob engine.
      - SparkSql: SparkSql engine.
      - SparkJob: SparkJob engine.
      - FlinkJob: FlinkJob engine.
      - AuraJobV2: AuraJobV2 engine.
      - RayCluster: RayCluster engine.
      - RayJob: RayJob engine.
      - RayService: RayService engine.
    **Default Value**: N/A.
  --limit
    optional    integer    query    **Parameter Description**: Specifies the maximum number of items returned per page.
    **Constraints**: N/A.
    **Value Range**: 1~100。
    **Default Value**: 10。
  --name
    optional    string    query    **Parameter Description**: Endpoint name, exact query.
    **Constraints**: N/A.
    **Value Range**: Length is 1-63 characters, following RFC 1035 specification, supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number.
    **Default Value**: N/A.
  --offset
    optional    integer    query    **Parameter Description**: Offset, indicating to start querying from this offset.
    **Constraints**: N/A.
    **Value Range**: 0~1000000000。
    **Default Value**: 0。
  --storage_id
    optional    string    query    **Parameter Description**: Storage resource ID, if not passed queries all storage operations record。
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --tags.[N]
    optional    array<string>    query    **Parameter Description**: Tag filter conditions, supports multiple tags.
    **Constraints**: Maximum 10 tags.
    **Value Range**: Format is key#value1,value2, multiple values separated by commas.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListV2Endpoints --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListV2Endpoints --skeleton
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
    "engine_types.[N]": [
      "value1"
    ],
    "limit": 1,
    "name": "value",
    "offset": 1,
    "storage_id": "value",
    "tags.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListV2Endpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
