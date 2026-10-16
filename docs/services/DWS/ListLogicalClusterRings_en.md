# ListLogicalClusterRings

Query available ring node information of a logical cluster.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/logical-clusters/rings`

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
hcloud DWS ListLogicalClusterRings --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cluster_rings.[N].ring_hosts.[N].host_name
    string    **Parameter Description**:
    Host name.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  cluster_rings.[N].ring_hosts.[N].back_ip
    string    **Parameter Description**:
    Backend IP address.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  cluster_rings.[N].ring_hosts.[N].cpu_cores
    integer    **Parameter Description**:
    Host CPU cores.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  cluster_rings.[N].ring_hosts.[N].memory
    number    **Parameter Description**:
    Host memory.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  cluster_rings.[N].ring_hosts.[N].disk_size
    number    **Parameter Description**:
    Host disk size.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  count
    integer    **Parameter Description**:
    Cluster ring count.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_rings": [
    {
      "ring_hosts": [
        {
          "back_ip": "172.16.73.90",
          "cpu_cores": 8,
          "disk_size": 800,
          "host_name": "host-172-16-20-246",
          "memory": 32
        },
        {
          "back_ip": "172.16.123.5",
          "cpu_cores": 8,
          "disk_size": 800,
          "host_name": "host-172-16-4-26",
          "memory": 32
        },
        {
          "back_ip": "172.16.92.175",
          "cpu_cores": 8,
          "disk_size": 800,
          "host_name": "host-172-16-43-90",
          "memory": 32
        }
      ]
    }
  ],
  "count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
