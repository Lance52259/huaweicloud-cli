# ListClusters

This API is used to query and display the cluster list.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/clusters`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, query all bound eps clusters, the value is all_granted_eps
```

## Examples

```bash
hcloud DWS ListClusters --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  clusters.[N].id
    string    Cluster ID
  clusters.[N].name
    string    Cluster name
  clusters.[N].status
    string    Cluster status. The value can be one of the following:
    - CREATING: The cluster is being created.
    - ACTIVE: The cluster is available.
    - FAILED: The cluster is unavailable.
    - CREATE_FAILED: The cluster failed to be created.
    - DELETING: The cluster is being deleted.
    - DELETE_FAILED: The cluster failed to be deleted.
    - DELETED: The cluster is deleted.
    - FROZEN
  clusters.[N].version
    string    Data warehouse version
  clusters.[N].updated
    string    Last modification time of a cluster. Format:ISO8601:YYYY-MM-DDThh:mm:ssZ
  clusters.[N].created
    string    Cluster creation time. Format:ISO8601:YYYY-MM-DDThh:mm:ssZ
  clusters.[N].port
    integer    Service port of a cluster.
  clusters.[N].endpoints.[N].connect_info
    string    Private network connection information
  clusters.[N].endpoints.[N].jdbc_url
    string    JDBC URL on the private network. The following is the default format:
    jdbc:postgresql://<connect_info>/<YOUR_DATABASE_NAME>
  clusters.[N].nodes.[N].id
    string    Instance ID
  clusters.[N].nodes.[N].status
    string    Instance status
    - 100: Creating
    - 199: Idle
    - 200: Available
    - 300: Unavailable
    - 303: Creation failed.
    - 304: Deleting
    - 305: Deletion failed.
    - 400: Deleted
  clusters.[N].nodes.[N].name
    string    Instance name.
  clusters.[N].tags.[N].key
    string    Key. A key can contain a maximum of 128 Unicode characters, which cannot be null.The first and last characters cannot be spaces.
    It cannot contain the following characters: =*<>\,|/
    Only letters, digits, hyphens (-), and underscores (_) are allowed.
  clusters.[N].tags.[N].value
    string    Value. A value can contain a maximum of 256 Unicode characters, which can be null.The first and last characters cannot be spaces.
    It cannot contain the following characters: =*<>\,|/
    Only letters, digits, hyphens (-), and underscores (_) are allowed.
  clusters.[N].user_name
    string    Username of the administrator
  clusters.[N].number_of_node
    integer    Number of nodes
  clusters.[N].recent_event
    integer    Number of events
  clusters.[N].availability_zone
    string    AZ
  clusters.[N].enterprise_project_id
    string    Enterprise project ID. The value 0 indicates the ID of the default enterprise project.
  clusters.[N].node_type
    string    Node type
  clusters.[N].vpc_id
    string    VPC ID
  clusters.[N].subnet_id
    string    Subnet ID
  clusters.[N].public_ip.public_bind_type
    string    Binding type of an EIP. The value can be one of the following:
    
    - auto_assign
    - not_use
    - bind_existing
  clusters.[N].public_ip.eip_id
    string    EIP ID
  clusters.[N].public_ip.ip_type
    string    **Parameter Explanation**:
    Type of the elastic public IP.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    null
  clusters.[N].public_ip.eip_address
    string    **Parameter Explanation**:
    The address of the elastic public IP.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    null
  clusters.[N].public_ip.band_width
    integer    **Parameter Explanation**:
    The bandwidth of the elastic public IP.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    null
  clusters.[N].public_ip.status
    string    **Parameter Explanation**:
    The status of the elastic public IP.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    null
  clusters.[N].public_ip.error_message
    string    **Parameter Explanation**:
    Error code of the elastic public IP.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    null
  clusters.[N].public_endpoints.[N].public_connect_info
    string    Public network connection information
  clusters.[N].public_endpoints.[N].jdbc_url
    string    JDBC URL of the public network.The following is the default format:
    jdbc:postgresql://<public_connect_info>/<YOUR_DATABASE_name>
  clusters.[N].action_progress.{*}
    string    The key indicates an ongoing task. The value indicates the task progress. The value can be one of the following:
    - CREATING
    - RESTORING
    - SNAPSHOTTING
    - GROWING
    - REBOOTING
    - SETTING_CONFIGURATION
    - CONFIGURING_EXT_DATASOURCE
    - ADD_CN_ING: A CN is being added.
    - DEL_CN_ING: A CN is being deleted.
    - REDISTRIBUTING
    - ELB_BINDING: ELB is being bound.
    - ELB_UNBINDING: ELB is being unbound.
    - ELB_SWITCHING: ELB nodes are being switched.
    - NETWORK_CONFIGURING: The network is being configured.
    - DISK_EXPANDING: The disk capacity is being expanded.
    - ACTIVE_STANDY_SWITCHOVER: The active-standby switchover is being performed.
    - CLUSTER_SHRINKING: The cluster is being scaled in.
    - SHRINK_CHECKING: Scale-in detection is in progress.
    - FLAVOR_RESIZING: The instance flavor is being changed.
    - MANAGE_IP_BINDING: Login is being enabled.
    - FINE_GRAINED_RESTORING: Fine-grained restoration is in progress.
    - DR_RECOVERING: DR recovery is in progress.
    - REPAIRING
  clusters.[N].sub_status
    string    Sub-status of clusters in the AVAILABLE state. The value can be one of the following:
    
    - NORMAL
    - READONLY
    - REDISTRIBUTING
    - REDISTRIBUTION-FAILURE
    - UNBALANCED
    - UNBALANCED | READONLY
    - DEGRADED
    - DEGRADED | READONLY
    - DEGRADED | UNBALANCED
    - UNBALANCED | REDISTRIBUTING
    - UNBALANCED | REDISTRIBUTION-FAILURE
    - READONLY | REDISTRIBUTION-FAILURE
    - UNBALANCED | READONLY | REDISTRIBUTION-FAILURE
    - DEGRADED | REDISTRIBUTION-FAILURE
    - DEGRADED | UNBALANCED | REDISTRIBUTION-FAILURE
    - DEGRADED | UNBALANCED | READONLY | REDISTRIBUTION-FAILURE
    - DEGRADED | UNBALANCED | READONLY
  clusters.[N].task_status
    string    Cluster management task. The value can be one of the following:
    
    - UNFREEZING
    - FREEZING
    - RESTORING
    - SNAPSHOTTING
    - GROWING
    - REBOOTING
    - SETTING_CONFIGURATION
    - CONFIGURING_EXT_DATASOURCE
    - DELETING_EXT_DATASOURCE
    - REBOOT_FAILURE
    - RESIZE_FAILURE
    - ADD_CN_ING: A CN is being added.
    - DEL_CN_ING: A CN is being deleted.
    - CREATING_NODE: Add a node.
    - CREATE_NODE_FAILED: Failed to add the node.
    - DELETING_NODE: Delete a node.
    - DELETE_NODE_FAILED: Failed to delete the node.
    - REDISTRIBUTING
    - REDISTRIBUTE_FAILURE: Redistribution failed.
    - WAITING_REDISTRIBUTION: Waiting to be redistributed
    - REDISTRIBUTION_PAUSED: Redistribution is paused.
    - ELB_BINDING: ELB is being bound.
    - ELB_BIND_FAILED: Failed to associate ELB
    - ELB_UNBINDING: ELB is being unbound.
    - ELB_UNBIND_FAILED: Failed to disassociate ELB.
    - ELB_SWITCHING: ELB nodes are being switched.
    - ELB_SWITCHING_FAILED: Failed to switch ELB nodes.
    - NETWORK_CONFIGURING: The network is being configured.
    - NETWORK_CONFIG_FAILED: Failed to configure the network.
    - DISK_EXPAND_FAILED: Failed to expand the disk capacity.
    - DISK_EXPANDING: The disk capacity is being expanded.
    - ACTIVE_STANDY_SWITCHOVER: The active-standby switchover is being performed.
    - ACTIVE_STANDY_SWITCHOVER_FAILURE: The active-standby switchover failed.
    - CLUSTER_SHRINK_FAILED: Failed to scalein.
    - CLUSTER_SHRINKING: The cluster is being scaled in.
    - SHRINK_CHECK_FAILED: The scale-in detection failed.
    - SHRINK_CHECKING: Scale-in detection is in progress.
    - FLAVOR_RESIZING_FAILED: Failed to change the flavor.
    - FLAVOR_RESIZING: The instance flavor is being changed.
    - MANAGE_IP_BIND_FAILED: Failed to enable login.
    - MANAGE_IP_BINDING: Login is being enabled.
    - ORDER_PENDING: The order is pending to be paid.
    - FINE_GRAINED_RESTORING: Fine-grained restoration is in progress.
    - DR_RECOVERING: DR recovery is in progress.
  clusters.[N].security_group_id
    string    Security group ID
  clusters.[N].failed_reasons.error_code
    string    Error code
  clusters.[N].failed_reasons.error_msg
    string    Error message
  count
    integer    Total number of cluster objects
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clusters": [
    {
      "action_progress": {
        "SNAPSHOTTING": "20%"
      },
      "availability_zone": "cn-north-4b",
      "created": "2016-02-10T14:26:14Z",
      "endpoints": [
        {
          "connect_info": "dws-1.cn-north-4.dwscloud.com",
          "jdbc_url": "jdbc:postgresql://dws-1.cn-north-4.dwscloud.com/gaussdb"
        }
      ],
      "enterprise_project_id": "0",
      "id": "7d85f602-a948-4a30-afd4-e84f47471c15",
      "name": "dws-1",
      "node_type": "dws.d1.xlarge.ultrahigh",
      "nodes": [
        {
          "id": "acaf62a4-41b3-4106-bf6b-2f669d88291e",
          "name": "dws-1-dws-cn-cn-1-1",
          "status": "200"
        },
        {
          "id": "d32de51e-4fcd-4e5a-a9dc-bb903abb494b",
          "name": "dws-1-dws-cn-cn-2-1",
          "status": "200"
        },
        {
          "id": "d71a4a25-c9bc-4ffd-9f4a-e422aef327f9",
          "name": "dws-1-dws-cn-cn-3-1",
          "status": "200"
        }
      ],
      "number_of_node": 3,
      "port": 8000,
      "public_endpoints": [
        {
          "jdbc_url": "jdbc:postgresql://dws-1.cn-north-4.dwscloud.com/gaussdb",
          "public_connect_info": "dws-1.cn-north-4.dwscloud.com"
        }
      ],
      "public_ip": {
        "eip_id": "85b20d7e-9eb7-4b2a-98f3-3c8843ea3574",
        "public_bind_type": "auto_assign"
      },
      "recent_event": 6,
      "security_group_id": "dc3ec145-9029-4b39-b5a3-ace5a01f772b",
      "status": "AVAILABLE",
      "sub_status": "READONLY",
      "subnet_id": "374eca02-cfc4-4de7-8ab5-dbebf7d9a720",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value2"
        }
      ],
      "task_status": "SNAPSHOTTING",
      "updated": "2016-02-10T14:28:14Z",
      "user_name": "dbadmin",
      "version": "1.2.0",
      "vpc_id": "85b20d7e-9eb7-4b2a-98f3-3c8843ea3574"
    }
  ],
  "count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
