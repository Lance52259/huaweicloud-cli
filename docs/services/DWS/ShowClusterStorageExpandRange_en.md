# ShowClusterStorageExpandRange

This interface can be used to view the supported scale-out range for disk scale-out.
**Constraints**:
The disk scale-out function is supported only by version 8.1.1.203 and later, and the cluster creation specification must be of the cloud data warehouse SSD disk or real-time data warehouse type.
In the pay-per-use + discount package consumption mode, the storage exceeding the discount package after scale-out will be charged on a pay-per-use basis.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/storage-expand-range`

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
hcloud DWS ShowClusterStorageExpandRange --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  min_size
    integer    **Parameter Description**:
    Minimum disk capacity per node after scale-out (in GB).
    **Value Range**:
    N/A.
  max_size
    integer    **Parameter Description**:
    Maximum disk capacity per node after scale-out (in GB).
    **Value Range**:
    N/A.
  current_size
    integer    **Parameter Description**:
    Current disk value (in GB).
    **Value Range**:
    N/A.
  step
    integer    **Parameter Description**:
    Disk step size (in GB). For example, if the current per-node disk is 20GB and the step size is 20, the per-node disk size after scale-out is at least 40GB.
    **Value Range**:
    Greater than or equal to 10.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current_size": 20,
  "max_size": 2000,
  "min_size": 20,
  "step": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
