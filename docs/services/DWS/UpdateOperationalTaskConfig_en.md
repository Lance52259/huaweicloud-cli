# UpdateOperationalTaskConfig

Modify the common configuration of scheduling O&M tasks.

- Service: DWS (DWS)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/clusters/{{cluster_id}}/operational-tasks/configuration`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --parallel_max
    optional    integer    body    **Parameter Description**:
    Maximum concurrency of VacuumFull O&M tasks on user tables.
    **Constraints**:
    N/A.
    **Value Range**:
    1~24
    **Default Value**:
    N/A.
  --parallel_min
    optional    integer    body    **Parameter Description**:
    Minimum concurrency of VacuumFull O&M tasks on user tables.
    **Constraints**:
    N/A.
    **Value Range**:
    1~24
    **Default Value**:
    N/A.
  --small_cu_percentage
    optional    number    body    **Parameter Description**:
    Small CU proportion.
    **Constraints**:
    N/A.
    **Value Range**:
    0.01~99.99。
    **Default Value**:
    N/A.
  --small_cu_rows_limit
    optional    integer    body    **Parameter Description**:
    Small CU threshold.
    **Constraints**:
    N/A.
    **Value Range**:
    0~1000。
    **Default Value**:
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS UpdateOperationalTaskConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS UpdateOperationalTaskConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "parallel_max": 0,
    "parallel_min": 0,
    "small_cu_percentage": 0,
    "small_cu_rows_limit": 0
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS UpdateOperationalTaskConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    Empty response for successful requests.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
