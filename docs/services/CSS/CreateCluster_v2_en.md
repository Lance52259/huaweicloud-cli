# CreateCluster

This API is used to create a cluster with multiple node types (for example, ess, ess-cold, ess-client, ess-master).

- Service: CSS (CSS)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/clusters`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster.availability_zone
    required    string    body    AZ.
  --cluster.datastore.type
    required    string    body    Engine type. Elasticsearch is supported.
  --cluster.datastore.version
    required    string    body    Version of the CSS cluster engine. For details, see CSS [Supported Cluster Versions](css_03_0056.xml).
  --cluster.name
    required    string    body    Cluster name It can contain 4 to 32 characters. Only digits, letters, hyphens (-), and underscores (_) are allowed. The value must start with a letter.
  --cluster.nics.netId
    required    string    body    Subnet ID (network ID).
  --cluster.nics.securityGroupId
    required    string    body    Security group ID.
  --cluster.nics.vpcId
    required    string    body    VPC ID, which is used for configuring cluster network.
  --cluster.roles.[N].flavorRef
    required    string    body    Instance flavor. For details about the current instance flavor, see the **name** attribute in [Obtaining the Instance Specifications List](ListFlavors.xml).
  --cluster.roles.[N].instanceNum
    required    integer    body    Number of instances.
    - If **ess** is selected, you can set the value to 1 to 32.
    
      - If both **ess** and **ess-master** are selected, you can set the value to 1 to 200.
    
      - If both **ess** and **ess-client** are selected, you can set the value to 1 to 32.
    
      - If both **ess** and **ess-cold** are selected, you can set the value to 32.
    - If **ess-master** is selected, you can set the value to 3 to 10.
    - If **ess-client** is selected, you can set the value to 1 to 32.
    - If **ess-cold** is selected, you can set the value to 1 to 32.
  --cluster.roles.[N].type
    required    string    body    Instance type. Select at least one. Example:
    
    - **ess-master** indicates a master node.
    - **ess-client** indicates a client node.
    - **ess-cold** indicates a cold data node.
    - **ess** indicates a data node.
  --cluster.roles.[N].volume.size
    required    integer    body    Volume size. The value must be greater than 0 and a multiple of 4 and 10. Unit: GB
  --cluster.roles.[N].volume.volume_type
    required    string    body    Volume type.
    
    - **COMMON**: common I/O
    - **HIGH**: high I/O
    - **ULTRAHIGH**: Ultra-high I/O
  --cluster.adminPwd
    optional    string    body    Password of the cluster user **admin** in security mode. This parameter is mandatory only when **authorityEnable** is set to **true**. Input requirements:
    - Must contain 8 to 32 characters.
    - Must contain at least three of the following character types: letters, digits, and special characters ~!@#$%^&*()-_=+\\|[{}];:,<.>/?
  --cluster.authorityEnable
    optional    boolean    body    Whether to enable authentication. The value can be **true** or **false**. Authentication is disabled by default.
    
    - **true**: Authentication is enabled for the cluster.
    - **false**: Authentication is disabled for the cluster.
    
    This parameter is supported in clusters 6.5.4 or later.
  --cluster.backupStrategy.agency
    optional    string    body    IAM agency used to access OBS.
    
    If none of the **bucket**, **base_path**, and **agency** parameters are specified, the system will automatically create an OBS bucket and an IAM agency. If the creation fails, you need to manually configure correct parameters.
  --cluster.backupStrategy.basePath
    optional    string    body    Storage path of the snapshot in the OBS bucket.
  --cluster.backupStrategy.bucket
    optional    string    body    Name of the OBS bucket used for backup.
  --cluster.backupStrategy.frequency
    optional    string    body    Snapshot rate parameter.
  --cluster.backupStrategy.keepday
    optional    integer    body    Number of days for which automatically created snapshots are retained. Value range: 1 to 90
  --cluster.backupStrategy.maxRestoreBytesPerSeconds
    optional    string    body    Configure the maximum recovery rate (per second) for each node, which means that when the recovery rate exceeds this value, 
    it will be rate-limited to prevent excessive resource consumption due to high rates, thereby affecting system stability. 
    The actual recovery rate may not always reach this value and can be influenced by factors such as OBS and disk performance.
  --cluster.backupStrategy.maxSnapshotBytesPerSeconds
    optional    string    body    Configure the maximum backup rate (per second) for each node, which means that when the backup rate exceeds this value, 
    it will be throttled to prevent excessive resource consumption due to high rates, thereby affecting system stability. 
    The actual backup rate may not always reach this value and can be influenced by factors such as OBS and disk performance.
  --cluster.backupStrategy.period
    optional    string    body    Time when a snapshot is automatically created every day. Snapshots can only be created on the hour. The time format is the time followed by the time zone, specifically, **HH:mm z**. In the format, **HH:mm** refers to the hour time and **z** refers to the time zone. For example, **00:00 GMT+08:00** and **01:00 GMT+08:00**.
  --cluster.backupStrategy.prefix
    optional    string    body    Prefix of a snapshot that is automatically created, which is manually entered. Enter up to 32 characters and start with a lowercase letter. Lowercase letters, digits, hyphens (-), and underscores (_) are allowed.
  --cluster.desc
    optional    string    body    Cluster Description.
  --cluster.diskEncryption.systemCmkid
    optional    string    body    Disk Key ID.
  --cluster.diskEncryption.systemEncrypted
    optional    string    body    Whether to enable disk encryption. By enabling disk encryption, the data disks of cluster nodes are encrypted using KMS to ensure the security of data storage.
  --cluster.enterprise_project_id
    optional    string    body    Enterprise project ID. When creating a cluster, associate the enterprise project ID with the cluster. The value can contain a maximum of 36 characters. It is string **0** or in UUID format with hyphens (-). Value **0** indicates the default enterprise project.
  --cluster.httpsEnable
    optional    boolean    body    Whether communication is encrypted on the cluster. The value can be **true** or **false**. By default, communication encryption is disabled. If **httpsEnable** is set to **true**, **authorityEnable** must be set to **true**.- **true**: Communication is encrypted on the cluster.- **false**: Communication is not encrypted on the cluster.This parameter is supported in clusters 6.5.4 or later.
  --cluster.ipv6_enable
    optional    boolean    body    Is the cluster configured to automatically assign IPv6 addresses?
  --cluster.loadBalance.dualstackEnable
    optional    boolean    body    Whether to enable IPv4/IPv6 dual-stack networking.
  --cluster.loadBalance.endpointWithDnsName
    optional    boolean    body    Whether to enable the private domain name.
    - **true**: The private zone is enabled.
    - **false**: The private zone is disabled.
  --cluster.loadBalance.professionVpcep
    optional    boolean    body    Create a professional terminal node.
  --cluster.loadBalance.vpcPermissions.[N]
    optional    array<string>    body    Access control.
  --cluster.nics.ips.[N]
    optional    array<string>    body    Node IP information is configured when creating a cluster with a specified IP.
  --cluster.payInfo.isAutoPay
    optional    integer    body    Whether an order is automatically paid from your Huawei Cloud account.
    - **1**: Yes. (Discounts and coupons are automatically selected. The fee will be automatically deducted from your Huawei Cloud account.) If the automatic payment fails, an unpaid order will be generated, and you need to manually complete the payment. (During manual payment, you can still modify the discounts and coupons that were automatically selected.)
    - **2**: No. (The customer needs to manually pay for the bill. Discounts and coupons can be used.) The default value is **0**.
  --cluster.payInfo.isAutoRenew
    optional    integer    body    Whether to automatically renew the subscription. If this parameter is not specified, the subscription is not automatically renewed.
    - **1**: Yes
    - **2**: No (default value)
  --cluster.payInfo.payModel
    optional    integer    body    Subscription period type.
    - **2**: Monthly
    - **3**: Yearly
  --cluster.payInfo.period
    optional    integer    body    Subscribed periods.
    - If **payModel** is **2**, the value range is 1 to 9.
    - If **payModel** is **3**, the value range is 1 to 3.
  --cluster.publicIPReq.eip.bandWidth.size
    optional    integer    body    Bandwidth range.
  --cluster.publicIPReq.eipId
    optional    string    body    EIP ID.
  --cluster.publicIPReq.elbWhiteListReq.enableWhiteList
    optional    boolean    body    Whether to enable the public network access control.
  --cluster.publicIPReq.elbWhiteListReq.whiteList
    optional    string    body    Public network access control whitelist. Separate the whitelisted network segments or IP addresses with commas (,), and each of them must be unique.
  --cluster.publicIPReq.publicBindType
    optional    string    body    Whether to automatically bind an EIP. Specifies whether to automatically bind an EIP. Currently, only **auto_assign** is supported.
  --cluster.publicKibanaReq.eipSize
    optional    integer    body    Bandwidth range.
  --cluster.publicKibanaReq.elbWhiteList.enableWhiteList
    optional    boolean    body    Whether to enable the Kibana access control.
  --cluster.publicKibanaReq.elbWhiteList.whiteList
    optional    string    body    Whitelist. Separate the whitelisted network segments or IP addresses with commas (,), and each of them must be unique.
  --cluster.tags.[N].key
    optional    string    body    Tag key. The value can contain 1 to 36 characters. It can only contain digits, letters, hyphens (-), and underscores (_).
  --cluster.tags.[N].value
    optional    string    body    Tag value. The value can contain 0 to 43 characters. It can only contain digits, letters, hyphens (-), and underscores (_).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS CreateCluster/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS CreateCluster/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster": {
      "adminPwd": "string",
      "authorityEnable": true,
      "availability_zone": "cn-north-4b",
      "backupStrategy": {
        "agency": "string",
        "basePath": "string",
        "bucket": "string",
        "frequency": "DAY",
        "keepday": 7,
        "maxRestoreBytesPerSeconds": 40,
        "maxSnapshotBytesPerSeconds": 40,
        "period": "16:00 GMT+08:00",
        "prefix": "snapshot"
      },
      "datastore": {
        "type": "elasticsearch",
        "version": "7.6.2"
      },
      "desc": "string",
      "diskEncryption": {
        "systemCmkid": "string",
        "systemEncrypted": "string"
      },
      "enterprise_project_id": "3e1c74a0-86a0-40e9-bdc9-c6b9e46cf81b",
      "httpsEnable": true,
      "ipv6_enable": true,
      "loadBalance": {
        "dualstackEnable": true,
        "endpointWithDnsName": true,
        "professionVpcep": true,
        "vpcPermissions": [
          {}
        ]
      },
      "name": "ES-Test",
      "nics": {
        "ips": [
          {}
        ],
        "netId": "af1c65ae-c494-4e24-acd8-81d6b355c9f1",
        "securityGroupId": "7e3fed21-1a44-4101-ab29-34e57124f614",
        "vpcId": "fccd753c-91c3-40e2-852f-5ddf76d1a1b2"
      },
      "payInfo": {
        "isAutoPay": 1,
        "isAutoRenew": 1,
        "payModel": 2,
        "period": 1
      },
      "publicIPReq": {
        "eip": {
          "bandWidth": {
            "size": 1
          }
        },
        "eipId": "string",
        "elbWhiteListReq": {
          "enableWhiteList": true,
          "whiteList": "10.0.0.47"
        },
        "publicBindType": "auto_assign"
      },
      "publicKibanaReq": {
        "eipSize": 1,
        "elbWhiteList": {
          "enableWhiteList": true,
          "whiteList": "10.0.0.47"
        }
      },
      "roles": [
        {
          "flavorRef": "ess.spec-4u16g",
          "instanceNum": 3,
          "type": "ess",
          "volume": {
            "size": 100,
            "volume_type": "COMMON"
          }
        }
      ],
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS CreateCluster/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cluster.id
    string    Cluster ID.
  cluster.name
    string    Cluster name
  orderId
    string    Order ID. For a yearly/monthly cluster, only the **ordeld** parameter is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
