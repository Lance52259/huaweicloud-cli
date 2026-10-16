# ListClustersDetails

This API is used to query and display the cluster list and cluster status.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --datastoreType
    optional    string    query    Specifies the cluster engine type for the query.
  --limit
    optional    integer    query    Number of clusters to be queried. The default value is 10, indicating that the information about 10 clusters is queried at a time.
  --offset
    optional    integer    query    The start value of the query. The default value is 1, indicating that the query starts from the first cluster.
```

## Examples

```bash
hcloud CSS ListClustersDetails/v1 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  totalSize
    integer    Number of clusters
  clusters.[N].datastore.type
    string    Engine type. Currently, only Elasticsearch is supported.
  clusters.[N].datastore.version
    string    Version of the CSS cluster engine. For details, see CSS [Supported Cluster Versions](css_03_0056.xml).
  clusters.[N].datastore.supportSecuritymode
    boolean    Whether to support safe mode.
  clusters.[N].datastore.subVersion
    string    Cluster release version number.
  clusters.[N].datastore.isEosCluster
    boolean    Indicates whether the cluster release version is EOS.
  clusters.[N].snapshotPolicy.backupEnable
    boolean    Is the cluster configured to enable automatic snapshots?
  clusters.[N].snapshotPolicy.bakPeriod
    string    Snapshot backup time.
  clusters.[N].snapshotPolicy.bakFrequency
    string    Snapshot backup interval.
  clusters.[N].snapshotPolicy.bakKeepDay
    integer    Number of snapshot backups retained.
  clusters.[N].instances.[N].status
    string    Node status.
    
    - **100**: Creating
    - **200**: Available
    - **303**: Unavailable, for example, due to a creation failure.
  clusters.[N].instances.[N].type
    string    Type of the current node.
  clusters.[N].instances.[N].id
    string    Instance ID.
  clusters.[N].instances.[N].name
    string    Instance name.
  clusters.[N].instances.[N].specCode
    string    Node specifications.
  clusters.[N].instances.[N].azCode
    string    AZ of a node.
  clusters.[N].instances.[N].ip
    string    Instance IP address.
  clusters.[N].instances.[N].volume.type
    string    Type of the disk used by the instance.
  clusters.[N].instances.[N].volume.size
    integer    Instance disk information
  clusters.[N].instances.[N].volume.resourceIds.[N]
    array<string>    -
  clusters.[N].instances.[N].resourceId
    string    -
  clusters.[N].instances.[N].subnetId
    string    The subnet ID of the current node in the cluster.
  clusters.[N].publicKibanaResp.eipSize
    integer    Bandwidth range. Unit: Mbit/s
  clusters.[N].publicKibanaResp.elbWhiteListResp.enableWhiteList
    boolean    Whether the Kibana access control is enabled.
    - **true**: Access control is enabled.
    - **false**: Access control is disabled.
  clusters.[N].publicKibanaResp.elbWhiteListResp.whiteList
    string    Whitelist of public network for accessing Kibana.
  clusters.[N].publicKibanaResp.publicKibanaIp
    string    Specifies the IP address for accessing Kibana.
  clusters.[N].publicKibanaResp.bandwidthResourceId
    string    Resource id for ES Public network access.
  clusters.[N].elbWhiteList.enableWhiteList
    boolean    Whether the public network access control is enabled.
    - **true**: Public network access control is enabled.
    - **false**: Public network access control is disabled.
  clusters.[N].elbWhiteList.whiteList
    string    Whitelist for public network access.
  clusters.[N].updated
    string    Last modification time of a cluster. The format is **ISO8601: CCYY-MM-DDThh:mm:ss**.
  clusters.[N].name
    string    Cluster name
  clusters.[N].publicIp
    string    Public IP address information.
  clusters.[N].created
    string    Cluster creation time. The format is **ISO8601: CCYY-MM-DDThh:mm:ss**.
    
    The returned cluster list is sorted by creation time in descending order. The latest cluster is displayed at the top.
  clusters.[N].id
    string    Cluster ID.
  clusters.[N].status
    string    Cluster status.
    
    - **100**: Creating
    - **200**: Available
    - **303**: Unavailable, for example, due to a creation failure.
  clusters.[N].endpoint
    string    IP address and port number of the user used to access the VPC.
  clusters.[N].vpcId
    string    ID of a VPC.
  clusters.[N].subnetId
    string    Subnet ID.
  clusters.[N].securityGroupId
    string    Security group ID.
  clusters.[N].bandwidthSize
    integer    Public network bandwidth. Unit: Mbit/s
  clusters.[N].httpsEnable
    boolean    Communication encryption status.
    - **false**: Communication encryption is not enabled.
    - **true**: Communication encryption is enabled.
  clusters.[N].authorityEnable
    boolean    Whether to enable authentication.
    - **true**: Authentication is enabled for the cluster.
    - **false**: Authentication is not enabled for the cluster.
  clusters.[N].diskEncrypted
    boolean    Whether disks are encrypted.
    
    - **true**: Disks are encrypted.
    - **false**: Disk are not encrypted.
  clusters.[N].backupAvailable
    boolean    Whether the snapshot function is enabled.
    - **true**: The snapshot function is enabled.
    - **false**: The snapshot function is disabled.
  clusters.[N].actionProgress
    object    Cluster behavior progress, which shows the progress of cluster creation and scaling in percentage. **CREATING** indicates the progress of creation.
  clusters.[N].actions.[N]
    array<string>    Current behavior of a cluster. **REBOOTING** indicates that the cluster is being restarted. **GROWING** indicates that the cluster is being scaled. **RESTORING** indicates that the cluster is being restored. **SNAPSHOTTING** indicates that a snapshot is being created.
  clusters.[N].enterpriseProjectId
    string    ID of the enterprise project that a cluster belongs to.
    If the user of the cluster does not enable the enterprise project, the setting of this parameter is not returned.
  clusters.[N].tags.[N].key
    string    Tag key.
  clusters.[N].tags.[N].value
    string    Tag value.
  clusters.[N].failedReason.errorCode
    string    Error code.
    
    - **CSS.6000**: A cluster fails to be created.
    - **CSS.6001**: A cluster fails to be scaled out.
    - **CSS.6002**: A cluster fails to be restarted.
    - **CSS.6004**: A node fails to be created in a cluster.
    - **CSS.6005**: A service fails to be initialized.
  clusters.[N].failedReason.errorMsg
    string    Error details.
  clusters.[N].period
    boolean    Whether a cluster is billed on the yearly/monthly mode.
    - **true**: The cluster is billed on the yearly/monthly mode.
    - **false**: The cluster is billed on the pay-per-use mode.
  clusters.[N].bandwidthResourceId
    string    Resource id for ES Public network access.
  clusters.[N].ipv6Endpoint
    string    Cluster intranet access IPv6 address and port number.
  clusters.[N].cmkId
    string    The disk encryption key ID currently used by the cluster.
  clusters.[N].currentSubnetIds
    string    The current subnet of the cluster node.
  clusters.[N].desc
    string    Cluster Description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
