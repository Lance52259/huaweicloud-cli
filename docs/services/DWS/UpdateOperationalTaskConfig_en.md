# UpdateOperationalTaskConfig

Modify the common configuration of scheduling O&M tasks.

- Service: DWS (DWS)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/clusters/{{cluster_id}}/operational-tasks/configuration`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DWS UpdateOperationalTaskConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS UpdateOperationalTaskConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "parallel_max": 1,
    "parallel_min": 1,
    "small_cu_percentage": 1,
    "small_cu_rows_limit": 1
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS UpdateOperationalTaskConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
