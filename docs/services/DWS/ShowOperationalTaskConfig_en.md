# ShowOperationalTaskConfig

Query the common configuration of scheduling O&M tasks.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/operational-tasks/configuration`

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
```

## Examples

```bash
hcloud DWS ShowOperationalTaskConfig --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  configuration.parallel_min
    integer    **Parameter Description**:
    Minimum concurrency of VacuumFull O&M tasks on user tables.
    **Constraints**:
    N/A.
    **Value Range**:
    1~24
    **Default Value**:
    N/A.
  configuration.parallel_max
    integer    **Parameter Description**:
    Maximum concurrency of VacuumFull O&M tasks on user tables.
    **Constraints**:
    N/A.
    **Value Range**:
    1~24
    **Default Value**:
    N/A.
  configuration.small_cu_rows_limit
    integer    **Parameter Description**:
    Small CU threshold.
    **Constraints**:
    N/A.
    **Value Range**:
    0~1000。
    **Default Value**:
    N/A.
  configuration.small_cu_percentage
    number    **Parameter Description**:
    Small CU proportion.
    **Constraints**:
    N/A.
    **Value Range**:
    0.01~99.99。
    **Default Value**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration": {
    "parallel_max": 20,
    "parallel_min": 1,
    "small_cu_percentage": 55,
    "small_cu_rows_limit": 1000
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
