# ShowClusterVolume

Query node disk usage information on the tenant side.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/volume`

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
hcloud DWS ShowClusterVolume --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  duplicate
    integer    **Parameter Description**:
    Disk count per node.
    **Value Range**:
    N/A.
  disk_info_list.[N].percentage
    string    **Parameter Description**:
    Used percentage.
    **Value Range**:
    N/A.
  disk_info_list.[N].id
    string    **Parameter Description**:
    Node ID.
    **Value Range**:
    N/A.
  disk_info_list.[N].name
    string    **Parameter Description**:
    Node name.
    **Value Range**:
    N/A.
  disk_info_list.[N].disk_capacity
    string    **Parameter Description**:
    Disk flavor.
    **Value Range**:
    N/A.
  disk_info_list.[N].disk_used
    string    **Parameter Description**:
    Used amount.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "disk_info_list": [
    {
      "disk_capacity": "400",
      "disk_used": "8.74",
      "id": "7240fb6b-c8d9-43da-9177-1540117989b5",
      "name": "dws-cluster-7-dws-cn-cn-3-1",
      "percentage": "2.18"
    },
    {
      "disk_capacity": "400",
      "disk_used": "8.78",
      "id": "af4c33f3-27bd-4a07-90a4-5a0ad2f50a13",
      "name": "dws-cluster-7-dws-cn-cn-2-1",
      "percentage": "2.19"
    },
    {
      "disk_capacity": "400",
      "disk_used": "9.82",
      "id": "d197f4f7-774f-4858-b1e3-ce2319bd59bf",
      "name": "dws-cluster-7-dws-cn-cn-1-1",
      "percentage": "2.45"
    }
  ],
  "duplicate": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
