# ShowClusterDetail

This API is used to query and display the details of a cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to query.
```

## Examples

```bash
hcloud CSS ShowClusterDetail/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  datastore.type
    string    Engine type. Currently, only Elasticsearch is supported.
  datastore.version
    string    Version of the CSS cluster engine. For details, see CSS [Supported Cluster Versions](css_03_0056.xml).
  datastore.subVersion
    string    Cluster release version number.
  datastore.isEosCluster
    boolean    Indicates whether the cluster release version is EOS.
  datastore.supportSecuritymode
    boolean    Does cluster authentication support secure mode?
  instances.[N].status
    string    Node status value.
    
    - **100**: An operation, such as creation, is in progress.
    - **200**: Available.
    - **303**: Unavailable, for example, due to a creation failure.
  instances.[N].resourceId
    string    -
  instances.[N].type
    string    Type of the current node.
  instances.[N].id
    string    Instance ID.
  instances.[N].name
    string    Instance name.
  instances.[N].specCode
    string    Node specifications.
  instances.[N].azCode
    string    AZ of a node.
  instances.[N].ip
    string    Instance IP address.
  instances.[N].volume.type
    string    Instance disk type
  instances.[N].volume.size
    integer    Instance disk size
  instances.[N].volume.resourceIds.[N]
    array<string>    -
  instances.[N].subnetId
    string    The subnet ID to which the current node belongs.
  publicKibanaResp.eipSize
    integer    Bandwidth range. Unit: Mbit/s
  publicKibanaResp.elbWhiteListResp.enableWhiteList
    boolean    Whether the Kibana access control is enabled.
    - **true**: Access control is enabled.
    - **false**: Access control is disabled.
  publicKibanaResp.elbWhiteListResp.whiteList
    string    Whitelist of public network for accessing Kibana.
  publicKibanaResp.publicKibanaIp
    string    Specifies the IP address for accessing Kibana.
  publicKibanaResp.bandwidthResourceId
    string    Resource id for ES Public network access.
  elbWhiteList.enableWhiteList
    boolean    Whether the public network access control is enabled.
    - **true**: Public network access control is enabled.
    - **false**: Public network access control is disabled.
  elbWhiteList.whiteList
    string    Whitelist for public network access.
  updated
    string    Last modification time of a cluster. The format is **ISO8601: CCYY-MM-DDThh:mm:ss**.
  name
    string    Cluster name
  publicIp
    string    Public IP address information.
  snapshotPolicy.backupEnable
    boolean    Is the cluster configured to enable automatic snapshots?
  snapshotPolicy.bakPeriod
    string    Snapshot backup time.
  snapshotPolicy.bakFrequency
    string    Snapshot backup interval.
  snapshotPolicy.bakKeepDay
    integer    Number of snapshot backups retained.
  created
    string    Cluster creation time. The format is **ISO8601: CCYY-MM-DDThh:mm:ss**.
  id
    string    Cluster ID.
  status
    string    Cluster status.
    
    - **100**: An operation, such as creation, is in progress.
    - **200**: Available.
    - **303**: Unavailable, for example, due to a creation failure.
  endpoint
    string    IP address and port number of the user used to access the VPC.
  vpcId
    string    VPC ID
  subnetId
    string    Subnet ID
  securityGroupId
    string    Security group ID.
  vpcepIp
    string    Endpoint IP address.
  vpcepIpv6Address
    string    Specifies the VPC endpoint IPv6 address.
  bandwidthSize
    integer    Public network bandwidth. Unit: Mbit/s
  httpsEnable
    boolean    Communication encryption status.
    - **false**: Communication encryption is not enabled.
    - **true**: Communication encryption is enabled.
  diskEncrypted
    boolean    Whether disks are encrypted.
    
    - **true**: Disks are encrypted.
    - **false**: Disk are not encrypted.
  authorityEnable
    boolean    Whether to enable authentication. The value can be **true** or **false**. Authentication is disabled by default.
    - **true**: Authentication is enabled for the cluster.
    - **false**: Authentication is not enabled for the cluster.
  backupAvailable
    boolean    Whether the snapshot function is enabled.
    - **true**: The snapshot function is enabled.
    - **false**: The snapshot function is disabled.
  actionProgress
    object    Cluster behavior progress, which shows the progress of cluster creation and scaling in percentage.
  actions.[N]
    array<string>    Current behavior of a cluster. **REBOOTING** indicates that the cluster is being restarted. **GROWING** indicates that the cluster is being scaled. **RESTORING** indicates that the cluster is being restored. **SNAPSHOTTING** indicates that a snapshot is being created.
  enterpriseProjectId
    string    ID of the enterprise project that a cluster belongs to.
    
    If the user of the cluster does not enable the enterprise project, the setting of this parameter is not returned.
  tags.[N].key
    string    Tag key.
  tags.[N].value
    string    Tag value.
  failedReason.errorCode
    string    Error code.
    
    - **CSS.6000**: A cluster fails to be created.
    - **CSS.6001**: A cluster fails to be scaled out.
    - **CSS.6002**: A cluster fails to be restarted.
    - **CSS.6004**: A node fails to be created in a cluster.
    - **CSS.6005**: A service fails to be initialized.
  failedReason.errorMsg
    string    Error details.
  period
    boolean    Whether a cluster is billed on the yearly/monthly mode.
    - **true**: The cluster is billed on the yearly/monthly mode.
    - **false**: The cluster is billed on the pay-per-use mode.
  bandwidthResourceId
    string    Resource id for ES Public network access.
  ipv6Endpoint
    string    Access the IPv6 address and port number within the cluster's internal network.
  supportVpcep
    boolean    Does the current cluster support enabling the terminal node service?
  cmkId
    string    The disk encryption key ID currently used by the cluster.
  orderId
    string    Order number for the subscription-based cluster.
  currentSubnetIds
    string    The subnets currently used by all nodes in the cluster, if there are multiple (up to two supported), should be separated by an English comma.
  desc
    string    Cluster Description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "actionProgress": {},
  "actions": [],
  "authorityEnable": true,
  "backupAvailable": true,
  "bandwidthSize": 0,
  "created": "2018-01-16T08:37:18",
  "datastore": {
    "type": "elasticsearch",
    "version": "x.x.x"
  },
  "diskEncrypted": false,
  "elbWhiteList": {
    "enableWhiteList": true,
    "whiteList": "10.10.10.10"
  },
  "endpoint": "192.168.0.x:9200",
  "enterpriseProjectId": "3e1c74a0-xxx-xxx-xxx-c6b9e46cf81b",
  "httpsEnable": true,
  "id": "5c77b71c-5b35-4f50-8984-76387e42451a",
  "instances": [
    {
      "azCode": "xx-xxx-xx",
      "id": "3c7fe582-a9f6-46fd-9d01-956bed4a8bbc",
      "ip": "192.168.0.x",
      "name": "ES-1-16-test17-ess-esn-1-1",
      "resourceId": "f0b26c12-eda7-4758-8b76-c891bd10abee",
      "specCode": "ess.spec-4u16g",
      "status": "200",
      "type": "ess",
      "volume": {
        "resourceIds": [
          "26c365a0-f114-4810-b3b1-b87c0ac077a6"
        ],
        "size": 40,
        "type": "COMMON"
      }
    }
  ],
  "name": "ES-1-16-test17",
  "period": false,
  "publicIp": "100.95.149.xx:9200",
  "publicKibanaResp": {
    "eipSize": 5,
    "elbWhiteListResp": {
      "enableWhiteList": true,
      "whiteList": "11.11.11.11"
    },
    "publicKibanaIp": "100.95.158.x"
  },
  "securityGroupId": "0347aabc-xxx-xxx-xxx-6b10a79701e2",
  "status": "200",
  "subnetId": "025d45f9-xxx-xxx-xxx-e852c6455a5e",
  "tags": [
    {
      "key": "k1",
      "value": "v1"
    }
  ],
  "updated": "2018-01-16T08:37:18",
  "vpcId": "07e7ab39-xxx-xxx-xxx-d3f28ea7f051",
  "vpcepIp": "192.168.0.203"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
