# ListLogicalClusterVolumes

Query logical cluster disk information.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/logical-clusters/volumes`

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
    Must be a valid DWS cluster ID.
    **Value Range**:
    36-digit UUID.
    **Default Value**:
    N/A.
  --limit
    optional    integer    query    **Parameter Description**:
    Page size.
    **Constraints**:
    N/A.
    **Value Range**:
    Greater than 0.
    **Default Value**:
    10
  --offset
    optional    integer    query    **Parameter Description**:
    Pagination offset, starting from 0, page number minus 1.
    **Constraints**:
    N/A.
    **Value Range**:
    Greater than or equal to 0.
    **Default Value**:
    0
```

## Examples

```bash
hcloud DWS ListLogicalClusterVolumes --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  volumes.[N].logical_cluster_name
    string    **Parameter Description**:
    Logical cluster name.
    **Value Range**:
    N/A.
  volumes.[N].usage
    string    **Parameter Description**:
    Disk usage.
    **Value Range**:
    N/A.
  volumes.[N].total
    string    **Parameter Description**:
    Total disk.
    **Value Range**:
    N/A.
  volumes.[N].percent
    string    **Parameter Description**:
    Disk usage ratio.
    **Value Range**:
    N/A.
  count
    integer    **Parameter Description**:
    Total number of logical cluster disks.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "volumes": [
    {
      "logical_cluster_name": "v3_logical",
      "percent": "0.10",
      "total": "10.0G",
      "usage": "1.0G"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
