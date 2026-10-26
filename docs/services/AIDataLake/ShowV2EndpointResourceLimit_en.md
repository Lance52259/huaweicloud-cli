# ShowV2EndpointResourceLimit

Query the endpoint configuration limits for each specification of the specified resource pool. Users can query the resource size and remaining amount for each specification of the compute resource pool, and the configurable CPU, memory, and card count list for each specification. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/workspaces/{{workspace_id}}/endpoint-limit`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --compute_id
    required    string    query    **Parameter Description**: Compute resource ID.
    **Constraints**: N/A.
    **Value Range**: Length is 36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --engine_type
    required    string    query    **Parameter Description**: Endpoint engine type list.
    **Constraints**: N/A.
    **Value Range**: 
      - AuraJob: AuraJob engine.
      - SparkSql: SparkSql engine.
      - SparkJob: SparkJob engine.
      - FlinkJob: FlinkJob engine.
      - AuraJobV2: AuraJobV2 engine.
      - RayJob: RayJob engine.
      - RayCluster: RayCluster engine.
      - RayService: RayService engine.
    **Default Value**: N/A.
  --id
    optional    string    query    **Parameter Description**: Endpoint ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake ShowV2EndpointResourceLimit --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake ShowV2EndpointResourceLimit --skeleton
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
    "engine_type": "value",
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake ShowV2EndpointResourceLimit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
