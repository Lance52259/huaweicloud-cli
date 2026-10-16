# ShowClusterDetail

This API is used to query cluster details.

- Service: CDM (CDM)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/clusters/{{cluster_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
```

## Examples

```bash
hcloud CDM ShowClusterDetail --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  publicEndpoint
    string    EIP bound to the cluster
  instances.[N].flavor.id
    string    VM flavor ID
  instances.[N].flavor.links.[N].rel
    string    Relationship
  instances.[N].flavor.links.[N].href
    string    Link address
  instances.[N].volume.type
    string    Type of disks on the node. Only local disks are supported.
  instances.[N].volume.size
    integer    Size of the disk on the node (GB)
  instances.[N].status
    string    Node status
    - **100**: creating 
    - **200**: normal 
    - **300**: failed 
    - **303**: failed to be created 
    - **400**: deleted 
    - **800**: frozen
  instances.[N].actions.[N]
    array<string>    Node operation status
    - **REBOOTING**: restarting
    - **RESTORING**: restoring 
    - **REBOOT_FAILURE**: failed to restart
  instances.[N].type
    string    Node type. Currently, only **cdm** is available.
  instances.[N].id
    string    Node VM ID
  instances.[N].name
    string    Name of the VM on the node
  instances.[N].isFrozen
    string    Whether the node is frozen. The value can be **0** (not frozen) or **1** (frozen).
  instances.[N].components
    string    Component
  instances.[N].config_status
    string    Node configuration status. The value is null when the cluster list is queried.
    - **In-Sync**: The configuration has been synchronized. 
    - **Applying**: The configuration is in progress. 
    - **Sync-Failure**: The configuration fails.
  instances.[N].role
    string    Instance role
  instances.[N].group
    string    Group
  instances.[N].links.[N].rel
    string    Relationship
  instances.[N].links.[N].href
    string    Link address
  instances.[N].paramsGroupId
    string    Group ID
  instances.[N].publicIp
    string    Public IP address
  instances.[N].manageIp
    string    Management IP address
  instances.[N].trafficIp
    string    Traffic IP address
  instances.[N].shard_id
    string    Slice ID
  instances.[N].manage_fix_ip
    string    Management fix IP address
  instances.[N].private_ip
    string    Private IP address
  instances.[N].internal_ip
    string    Internal IP address
  instances.[N].resource.[N].resource_id
    string    Resource ID
  instances.[N].resource.[N].resource_type
    string    Resource type: server
  security_group_id
    string    Security group ID
  subnet_id
    string    Subnet ID
  vpc_id
    string    VPC ID
  customerConfig.failureRemind
    string    Failure notification
  customerConfig.clusterName
    string    Cluster type
  customerConfig.serviceProvider
    string    Service provisioning
  customerConfig.localDisk
    string    Whether the disk is a local disk
  customerConfig.ssl
    string    Whether to enable SSL
  customerConfig.createFrom
    string    Source
  customerConfig.resourceId
    string    Resource ID
  customerConfig.flavorType
    string    Flavor type
  customerConfig.workSpaceId
    string    Workspace ID
  customerConfig.trial
    string    Trial
  datastore.type
    string    Type. Generally, the value is **cdm**.
  datastore.version
    string    Cluster version
  isAutoOff
    boolean    Auto shutdown
  publicEndpointDomainName
    string    Domain name for the EIP bound to the cluster
  bakExpectedStartTime
    string    Start time
  bakKeepDay
    integer    Retention duration
  maintainWindow.day
    string    Day of a week
  maintainWindow.startTime
    string    Start time
  maintainWindow.endTime
    string    End time
  recentEvent
    integer    Number of events
  flavorName
    string    Flavor name
  azName
    string    AZ name
  endpointDomainName
    string    Peer domain name
  publicEndpointStatus.status
    string    Status
  publicEndpointStatus.errorMessage
    string    Error message
  isScheduleBootOff
    boolean    Whether to enable scheduled startup/shutdown. The scheduled startup/shutdown and auto shutdown functions cannot be enabled at the same time.
  namespace
    string    Namespace
  eipId
    string    EIP ID
  failedReasons.CREATE_FAILED.errorCode
    string    Error code
  failedReasons.CREATE_FAILED.errorMsg
    string    Failure cause
  dbuser
    string    Database user
  links.[N].rel
    string    Relationship
  links.[N].href
    string    Link address
  clusterMode
    string    Cluster mode: sharding
  task.description
    string    Task description
  task.id
    string    Task ID
  task.name
    string    Task name
  created
    string    Cluster creation time in ISO 8601 format: YYYY-MM-DDThh:mm:ssZ
  statusDetail
    string    Cluster status: normal
  config_status
    string    Cluster configuration status
    - **In-Sync**: The configuration has been synchronized. 
    - **Applying**: The configuration is in progress. 
    - **Sync-Failure**: The configuration fails.
  actionProgress.CREATING
    string    Cluster creation progress, for example, **29%**
  actionProgress.GROWING
    string    Cluster expansion progress, for example, **29%**
  actionProgress.RESTORING
    string    Cluster restoration progress, for example, **29%**
  actionProgress.SNAPSHOTTING
    string    Cluster snapshotting progress, for example, **29%**
  actionProgress.REPAIRING
    string    Cluster repairing progress, for example, **29%**
  name
    string    Cluster name
  id
    string    Cluster ID
  isFrozen
    string    Whether the cluster is frozen. The value can be **0** (not frozen) or **1** (frozen).
  actions.[N]
    array<string>    Cluster configuration status. Options: 
              - **In-Sync**: The cluster configuration has been synchronized.
              - **Applying**: The cluster is being configured.
              - **Sync-Failure**: The cluster configuration failed.
  updated
    string    Cluster update time in ISO 8601 format: YYYY-MM-DDThh:mm:ssZ
  status
    string    Cluster status
    - **100**: creating
    - **200**: normal
    - **300**: failed
    - **303**: failed to be created
    - **800**: frozen
    - **900**: stopped
    - **910**: stopping
    - **920**: starting
  eps_id
    string    Enterprise project ID
  tags.[N].value
    string    Tag key
  tags.[N].key
    string    Tag value
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "actionProgress": {},
  "actions": "REBOOTING",
  "created": "2018-09-05T08:38:25",
  "id": "bae65496-643e-47ca-84af-948672de7eeb",
  "instances": [
    {
      "actions": "REBOOTING",
      "config_status": "In-Sync",
      "flavor": {
        "id": "fb8fe666-6734-4b11-bc6c-43d11db3c745"
      },
      "id": "635dce67-3df8-4756-b4c7-90e45e687367",
      "isFrozen": "0",
      "name": "cdm-c018",
      "status": "200",
      "type": "cdm",
      "volume": {
        "size": "100",
        "type": "LOCAL_DISK"
      }
    }
  ],
  "isFrozen": "0",
  "name": "cdm-c018",
  "publicEndpoint": "49.xx.xx.10",
  "status": "200",
  "statusDetail": "Normal",
  "updated": "2018-09-05T08:38:25"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
