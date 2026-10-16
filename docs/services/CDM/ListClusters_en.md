# ListClusters

This API is used to query the cluster list.

- Service: CDM (CDM)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/clusters`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CDM ListClusters --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  clusters.[N].customerConfig.failureRemind
    string    Failure notification
  clusters.[N].customerConfig.clusterName
    string    Cluster type
  clusters.[N].customerConfig.serviceProvider
    string    Service provisioning
  clusters.[N].customerConfig.localDisk
    string    Whether the disk is a local disk
  clusters.[N].customerConfig.ssl
    string    Whether to enable SSL
  clusters.[N].customerConfig.createFrom
    string    Source
  clusters.[N].customerConfig.resourceId
    string    Resource ID
  clusters.[N].customerConfig.flavorType
    string    Flavor type
  clusters.[N].customerConfig.workSpaceId
    string    Workspace ID
  clusters.[N].customerConfig.trial
    string    Trial
  clusters.[N].datastore.type
    string    Type. Generally, the value is **cdm**.
  clusters.[N].datastore.version
    string    Cluster version
  clusters.[N].instances.[N].flavor.id
    string    VM flavor ID
  clusters.[N].instances.[N].flavor.links.[N].rel
    string    Relationship
  clusters.[N].instances.[N].flavor.links.[N].href
    string    Link address
  clusters.[N].instances.[N].volume.type
    string    Type of disks on the node. Only local disks are supported.
  clusters.[N].instances.[N].volume.size
    integer    Size of the disk on the node (GB)
  clusters.[N].instances.[N].status
    string    Node status
    - **100**: creating 
    - **200**: normal 
    - **300**: failed 
    - **303**: failed to be created 
    - **400**: deleted 
    - **800**: frozen
  clusters.[N].instances.[N].actions.[N]
    array<string>    Node operation status
    - **REBOOTING**: restarting
    - **RESTORING**: restoring 
    - **REBOOT_FAILURE**: failed to restart
  clusters.[N].instances.[N].type
    string    Node type. Currently, only **cdm** is available.
  clusters.[N].instances.[N].id
    string    Node VM ID
  clusters.[N].instances.[N].name
    string    Name of the VM on the node
  clusters.[N].instances.[N].isFrozen
    string    Whether the node is frozen. The value can be **0** (not frozen) or **1** (frozen).
  clusters.[N].instances.[N].components
    string    Component
  clusters.[N].instances.[N].config_status
    string    Node configuration status. The value is null when the cluster list is queried.
    - **In-Sync**: The configuration has been synchronized. 
    - **Applying**: The configuration is in progress. 
    - **Sync-Failure**: The configuration fails.
  clusters.[N].instances.[N].role
    string    Instance role
  clusters.[N].instances.[N].group
    string    Group
  clusters.[N].instances.[N].links.[N].rel
    string    Relationship
  clusters.[N].instances.[N].links.[N].href
    string    Link address
  clusters.[N].instances.[N].paramsGroupId
    string    Group ID
  clusters.[N].instances.[N].publicIp
    string    Public IP address
  clusters.[N].instances.[N].manageIp
    string    Management IP address
  clusters.[N].instances.[N].trafficIp
    string    Traffic IP address
  clusters.[N].instances.[N].shard_id
    string    Slice ID
  clusters.[N].instances.[N].manage_fix_ip
    string    Management fix IP address
  clusters.[N].instances.[N].private_ip
    string    Private IP address
  clusters.[N].instances.[N].internal_ip
    string    Internal IP address
  clusters.[N].instances.[N].resource.[N].resource_id
    string    Resource ID
  clusters.[N].instances.[N].resource.[N].resource_type
    string    Resource type: server
  clusters.[N].azName
    string    AZ name
  clusters.[N].dbuser
    string    Database user
  clusters.[N].flavorName
    string    Flavor name
  clusters.[N].recentEvent
    integer    Number of events
  clusters.[N].isAutoOff
    boolean    Auto shutdown
  clusters.[N].isScheduleBootOff
    boolean    Whether to enable scheduled startup/shutdown. The scheduled startup/shutdown and auto shutdown functions cannot be enabled at the same time.
  clusters.[N].clusterMode
    string    Cluster mode: sharding
  clusters.[N].namespace
    string    Namespace
  clusters.[N].task.description
    string    Task description
  clusters.[N].task.id
    string    Task ID
  clusters.[N].task.name
    string    Task name
  clusters.[N].publicEndpoint
    string    EIP bound to the cluster
  clusters.[N].actionProgress.CREATING
    string    Cluster creation progress, for example, **29%**
  clusters.[N].actionProgress.GROWING
    string    Cluster expansion progress, for example, **29%**
  clusters.[N].actionProgress.RESTORING
    string    Cluster restoration progress, for example, **29%**
  clusters.[N].actionProgress.SNAPSHOTTING
    string    Cluster snapshotting progress, for example, **29%**
  clusters.[N].actionProgress.REPAIRING
    string    Cluster repairing progress, for example, **29%**
  clusters.[N].created
    string    Cluster creation time in ISO 8601 format: YYYY-MM-DDThh:mm:ssZ
  clusters.[N].bakExpectedStartTime
    string    Start time
  clusters.[N].bakKeepDay
    integer    Retention duration
  clusters.[N].name
    string    Cluster name
  clusters.[N].statusDetail
    string    Cluster status: normal
  clusters.[N].id
    string    Cluster ID
  clusters.[N].isFrozen
    string    Whether the cluster is frozen. The value can be **0** (not frozen) or **1** (frozen).
  clusters.[N].updated
    string    Cluster update time in ISO 8601 format: YYYY-MM-DDThh:mm:ssZ
  clusters.[N].status
    string    Cluster status
    - **100**: creating
    - **200**: normal
    - **300**: failed
    - **303**: failed to be created
    - **500**: restarting
    - **800**: frozen
    - **900**: stopped
    - **910**: stopping
    - **920**: starting
  clusters.[N].failedReasons.CREATE_FAILED.errorCode
    string    Error code
  clusters.[N].failedReasons.CREATE_FAILED.errorMsg
    string    Failure cause
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clusters": [
    {
      "actionProgress": {},
      "created": "2018-09-05T08:38:25",
      "id": "bae65496-643e-47ca-84af-948672de7eeb",
      "isFrozen": "0",
      "name": "cdm-c018",
      "publicEndpoint": "49.xx.xx.10",
      "status": "200",
      "statusDetail": "Normal",
      "updated": "2018-09-05T08:38:25"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
