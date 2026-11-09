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

Successful response (HTTP 200) fields:

```text
  [N].type
    string    **Parameter Description**: Resource type.
    **Value Range**: 
      - CPU: CPU resource.
      - GPU: GPU resource.
      - NPU: NPU resource.
  [N].spec_code
    string    **Parameter Description**: Resource specification.
    **Value Range**: Length is 1-64 characters.
  [N].compute_allocatable
    string    **Parameter Description**: Allocatable resource summary.
  [N].compute_allocatable.cpu
    integer    **Parameter Description**: Remaining CPU, in millicores.
    **Value Range**: Less than or equal to the CPU size of this specification in the resource pool.
  [N].compute_allocatable.mem
    integer    **Parameter Description**: Remaining memory, in MB.
    **Value Range**: Less than or equal to the memory size of this specification in the resource pool.
  [N].compute_allocatable.accelerator
    integer    **Parameter Description**: Remaining GPU, in cards.
    **Value Range**: Less than or equal to the GPU size of this specification in the resource pool.
  [N].compute_size
    string    **Parameter Description**: Resource total information.
  [N].compute_size.cpu
    integer    **Parameter Description**: Total CPU, in millicores.
    **Value Range**: Equal to the CPU size of this specification in the resource pool.
  [N].compute_size.mem
    integer    **Parameter Description**: Total memory, in MB.
    **Value Range**: Equal to the memory size of this specification in the resource pool.
  [N].compute_size.accelerator
    integer    **Parameter Description**: Total GPU, in cards.
    **Value Range**: Equal to the GPU count of this specification in the resource pool.
  [N].worker_sizes.[N].cpu
    integer    **Parameter Description**: CPU, in millicores.
    **Value Range**: Less than or equal to the CPU size of this specification in the resource pool.
  [N].worker_sizes.[N].mem
    integer    **Parameter Description**: Memory, in MB.
    **Value Range**: Less than or equal to the memory size of this specification in the resource pool.
  [N].worker_sizes.[N].accelerator
    integer    **Parameter Description**: GPU, in cards.
    **Value Range**: Less than or equal to the GPU size of this specification in the resource pool.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  "string"
]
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
### Error response example (HTTP 404)

```json
{
  "error_code": "AIDataLake.00010009",
  "error_msg": "No resources found.",
  "solution_msg": "Enter correct resource and project IDs."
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
