# ListLogicalClusters

Query the logical cluster list.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/logical-clusters`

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
hcloud DWS ListLogicalClusters --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  logical_clusters.[N].logical_cluster_id
    string    **Parameter Description**:
    Logical cluster ID.
    **Value Range**:
    N/A.
  logical_clusters.[N].logical_cluster_name
    string    **Parameter Description**:
    Logical cluster name.
    **Value Range**:
    N/A.
  logical_clusters.[N].cluster_rings.[N].ring_hosts.[N].host_name
    string    **Parameter Description**:
    Host name.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  logical_clusters.[N].cluster_rings.[N].ring_hosts.[N].back_ip
    string    **Parameter Description**:
    Backend IP address.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  logical_clusters.[N].cluster_rings.[N].ring_hosts.[N].cpu_cores
    integer    **Parameter Description**:
    Host CPU cores.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  logical_clusters.[N].cluster_rings.[N].ring_hosts.[N].memory
    number    **Parameter Description**:
    Host memory.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  logical_clusters.[N].cluster_rings.[N].ring_hosts.[N].disk_size
    number    **Parameter Description**:
    Host disk size.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  logical_clusters.[N].cluster_rings.[N].un_shrinkable_cluster_ring
    boolean    **Parameter Description**:
    Whether scale-in is allowed.
    **Constraints**:
    N/A.
    **Value Range**:
    false|true.
    **Default Value**:
    N/A.
  logical_clusters.[N].status
    string    **Parameter Description**:
    Logical cluster status.
    **Value Range**:
    - Failed: Failed.
    - Normal: Normal.
    - Unavailable: Unavailable.
    - Redistributing: Redistributing.
    - Redistribute_failed: Redistribution failed.
    - Deleted: Deleted.
  logical_clusters.[N].first_logical_cluster
    boolean    **Parameter Description**:
    Whether this is the first logical cluster. The first logical cluster created or converted in earlier versions cannot be deleted because it contains some system views.
    **Value Range**:
    N/A.
  logical_clusters.[N].action_info.action_name
    string    **Parameter Description**:
    Operation name.
    **Value Range**:
    Create: Create logical cluster
    Expand: Scale out logical cluster
    Restart: Restart logical cluster
    Delete: Delete logical cluster
    Shrink: Scale in logical cluster
    Grow: Scale out logical cluster
  logical_clusters.[N].action_info.progress
    integer    **Parameter Description**:
    Operation progress. Default is 10.
    **Value Range**:
    0~100
  logical_clusters.[N].action_info.completed
    boolean    **Parameter Description**:
    Whether the operation is complete.
    **Value Range**:
    N/A.
  logical_clusters.[N].action_info.start_time
    string    **Parameter Description**:
    Operation start time.
    **Value Range**:
    N/A.
  logical_clusters.[N].action_info.end_time
    string    **Parameter Description**:
    Operation end time.
    **Value Range**:
    N/A.
  logical_clusters.[N].action_info.result
    string    **Parameter Description**:
    Operation result. Default is an empty string.
    **Value Range**:
    success: Success.
    failed: Failed.
  logical_clusters.[N].action_info.logs
    string    **Parameter Description**:
    Operation log information.
    **Value Range**:
    N/A.
  logical_clusters.[N].edit_enable
    boolean    **Parameter Description**:
    Whether editing is allowed.
    **Value Range**:
    N/A.
  logical_clusters.[N].restart_enable
    boolean    **Parameter Description**:
    Whether restart is allowed.
    **Value Range**:
    N/A.
  logical_clusters.[N].delete_enable
    boolean    **Parameter Description**:
    Whether deletion is allowed.
    **Value Range**:
    N/A.
  logical_clusters.[N].add_to_elastic
    boolean    **Parameter Description**:
    Whether elastic scaling is allowed.
    **Value Range**:
    N/A.
  logical_clusters.[N].mode
    string    **Parameter Description**:
    Logical cluster mode.
    **Value Range**:
    N/A.
  logical_clusters.[N].waiting_for_killing
    integer    **Parameter Description**:
    Job waiting time.
    **Value Range**:
    N/A.
  logical_clusters.[N].cluster_type
    string    **Parameter Description**:
    Logical cluster type.
    **Value Range**:
    - createFromPlan: Planned elastic.
    - createFromElastic: Automatic elastic.
  logical_clusters.[N].node_list.[N].id
    string    **Parameter Description**:
    Node instance ID.
    **Value Range**:
    N/A.
  logical_clusters.[N].node_list.[N].name
    string    **Parameter Description**:
    Node instance name.
    **Value Range**:
    N/A.
  logical_clusters.[N].node_list.[N].status
    string    **Parameter Description**:
    Node status.
    **Value Range**:
    - ACTIVE: Normal.
    - FAILED: Unavailable.
  logical_clusters.[N].node_list.[N].inst_type
    string    **Parameter Description**:
    Node type.
    **Value Range**:
    - cn: Coordinator node.
    - dn: Data node.
  count
    integer    **Parameter Description**:
    Total number of logical clusters.
    **Value Range**:
    N/A.
  add_enable
    boolean    **Parameter Description**:
    As a mutually exclusive result, if there are other O&M operations in the cluster, this value is false, and a logical cluster cannot be added.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "add_enable": true,
  "count": 1,
  "logical_clusters": [
    {
      "action_info": {
        "action_name": "Grow",
        "completed": true,
        "end_time": "2023-06-05T02:11:50Z",
        "logs": null,
        "progress": 100,
        "result": "success",
        "start_time": "2023-06-05T01:58:43Z"
      },
      "add_to_elastic": true,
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
          ],
          "un_shrinkable_cluster_ring": true
        }
      ],
      "cluster_type": null,
      "delete_enable": false,
      "edit_enable": true,
      "first_logical_cluster": false,
      "logical_cluster_id": "fa9d69a0-3814-4fb9-98df-d9f4f5ef53ca",
      "logical_cluster_name": "elastic_group",
      "mode": null,
      "restart_enable": true,
      "status": "Normal"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
