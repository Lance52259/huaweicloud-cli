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
    "resource_type": "value"
  },
  "query": {
    "engine_types.[N]": [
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


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
