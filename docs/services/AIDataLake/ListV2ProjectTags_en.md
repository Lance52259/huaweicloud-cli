# ListV2ProjectTags

Query tags associated with the specified project list.This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/{{project_id}}/{{resource_type}}/tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    required    string    path    **Parameter Description**: Endpoint engine type list.
    **Constraints**: Cannot be empty.
    **Value Range**: 
      - aidatalake-workspace: Workspace.
      - aidatalake-endpoint-ray: Ray engine endpoint.
      - aidatalake-endpoint-aura: Aura engine endpoint.
      - aidatalake-endpoint-spark: Spark engine endpoint.
      - aidatalake-endpoint-flink: Flink engine endpoint.
      - aidatalake-compute: Compute resource.
    **Default Value**: N/A.
  --use_predefine_tags
    required    boolean    query    **Parameter Description**: Use predefined tags.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Use.
      - false: Do not use.
    **Default Value**: false。
  --engine_types
    optional    array    query    **Parameter Description**: Endpoint engine type list.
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
    optional    integer    query    **Parameter Description**: Query record count.
    **Constraints**: N/A.
    **Value Range**: 1~1000。
    **Default Value**: 1000。
  --offset
    optional    integer    query    **Parameter Description**: Offset, indicating to start querying from this offset.
    **Constraints**: N/A.
    **Value Range**: 0~1000000000。
    **Default Value**: 0。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ListV2ProjectTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ListV2ProjectTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "resource_type": "aidatalake-workspace"
  },
  "query": {
    "engine_types": [
      "value1"
    ],
    "limit": 1,
    "offset": 1,
    "use_predefine_tags": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ListV2ProjectTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Parameter Description**: Project tag total record count.
    **Value Range**: 0~2147483647。
  tags.[N].key
    string    **Parameter Description**: Project resource tag key.
    **Constraints**: N/A.
    **Value Range**: Length is 1-128 characters.
    **Default Value**: N/A.
  tags.[N].values.[N]
    array<string>    **Parameter Description**: Project resource tag value.
    **Constraints**: N/A.
    **Value Range**: Length is 0-255 characters.
    **Default Value**: N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "tag_key",
      "values": [
        "tag_value"
      ]
    }
  ],
  "total_count": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### Error response example (HTTP 408)

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
