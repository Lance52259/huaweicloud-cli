# CreateCluster

This API is used to create a cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster.datastore.type
    required    string    body    Engine type. Currently, only Elasticsearch is supported.
  --cluster.datastore.version
    required    string    body    Esasticsearch engine version. For details, see CSS [Supported Cluster Versions](css_03_0056.xml).
  --cluster.instance.flavorRef
    required    string    body    Instance flavor. For details about the current instance flavor, see the **name** attribute in [Obtaining the Instance Specifications List](ListFlavors.xml).
  --cluster.instance.nics.netId
    required    string    body    Subnet ID (network ID).
  --cluster.instance.nics.securityGroupId
    required    string    body    Security group ID.
  --cluster.instance.nics.vpcId
    required    string    body    VPC ID, which is used for configuring cluster network.
  --cluster.instance.volume.size
    required    integer    body    Volume size. The value must be greater than 0 and a multiple of 4 and 10. For details about the local disk size, see the diskrange attribute in [Obtaining the Instance Specifications List](ListFlavors.xml). Unit: GB
  --cluster.instance.volume.volume_type
    required    string    body    Volume type.
    
    - **COMMON**: common I/O
    - **HIGH**: high I/O
    - **ULTRAHIGH**: Ultra-high I/O
  --cluster.instanceNum
    required    integer    body    Number of clusters. The value range is 1 to 32.
  --cluster.name
    required    string    body    Cluster name It can contain 4 to 32 characters. Only digits, letters, hyphens (-), and underscores (_) are allowed. The value must start with a letter.
  --cluster.adminPwd
    optional    string    body    Password of the cluster user **admin** in security mode. This parameter is mandatory only if **authorityEnable** is set to **true**.
    
    
    - The administrator password must meet the following requirements:
    
      - The password can contain 8 to 32 characters.
    
      - Passwords must contain at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters (~!@#$%^&*()-_=+\\|[{}];:,<.>/?).
    
    
    - Weak password verification is required for a security cluster. You are advised to set a strong password.
  --cluster.authorityEnable
    optional    boolean    body    Whether to enable authentication. The value can be **true** or **false**. Authentication is disabled by default.
    
    - **true** indicates that authentication is enabled for the cluster.
    - **true** indicates that authentication is enabled for the cluster.
    
    This parameter is supported in clusters 6.5.4 or later.
  --cluster.backupStrategy.agency
    optional    string    body    IAM agency used to access OBS.
    
    If none of the bucket, basePath, and agency parameters are specified, the system will automatically create an OBS bucket and an IAM agency. If the creation fails, you need to manually configure correct parameters.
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
  --cluster.enterprise_project_id
    optional    string    body    Enterprise project ID. When creating a cluster, associate the enterprise project ID with the cluster. The value can contain a maximum of 36 characters. It is string **0** or in UUID format with hyphens (-). Value **0** indicates the default enterprise project.
  --cluster.httpsEnable
    optional    boolean    body    Whether communication is encrypted on the cluster. The value can be **true** or **false**. By default, communication encryption is disabled. If **httpsEnable** is set to **true**, **authorityEnable** must be set to **true**.
    
    - **true**: Communication is encrypted on the cluster.
    - **false**: Communication is not encrypted on the cluster.
    
    This parameter is supported in clusters 6.5.4 or later.
  --cluster.instance.availability_zone
    optional    string    body    AZ. A single AZ is created when this parameter is not specified.
    
    Separate multiple AZs with commas (,), for example, **az1,az2**. AZs must be unique. The number of nodes must be greater than or equal to the number of AZs.
    
    If the number of nodes is a multiple of the number of AZs, the nodes are evenly distributed to each AZ. If the number of nodes is not a multiple of the number of AZs, the absolute difference between node quantity in any two AZs is 1 at most.
  --cluster.payInfo.isAutoPay
    optional    integer    body    Whether to enable automatic payment from your Huawei Cloud account. This parameter takes effect only for yearly/monthly clusters.
    
    
    
    - **1**: Yes. (Discounts and coupons are automatically selected. The fee will be automatically deducted from your Huawei Cloud account.) If the automatic payment fails, an unpaid order will be generated, and you need to manually complete the payment. (During manual payment, you can still modify the discounts and coupons that were automatically selected.)
    
    
    - **0**: No. (The customer needs to manually pay for the bill. Discounts and coupons can be used.) The default value is **0**.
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
  --cluster.tags.[N].key
    optional    string    body    Tag key. The value can contain 1 to 36 characters. It can only contain digits, letters, hyphens (-), and underscores (_).
  --cluster.tags.[N].value
    optional    string    body    Tag value. The value can contain 0 to 43 characters. It can only contain digits, letters, hyphens (-), and underscores (_).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS CreateCluster/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS CreateCluster/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster": {
      "adminPwd": "string",
      "authorityEnable": true,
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
        "type": "Elasticsearch.",
        "version": "string"
      },
      "enterprise_project_id": "3e1c74a0-86a0-40e9-bdc9-c6b9e46cf81b",
      "httpsEnable": true,
      "instance": {
        "availability_zone": "string",
        "flavorRef": "ess.spec-4u16g",
        "nics": {
          "netId": "af1c65ae-c494-4e24-acd8-81d6b355c9f1",
          "securityGroupId": "7e3fed21-1a44-4101-ab29-34e57124f614",
          "vpcId": "fccd753c-91c3-40e2-852f-5ddf76d1a1b2"
        },
        "volume": {
          "size": 100,
          "volume_type": "COMMON"
        }
      },
      "instanceNum": 4,
      "name": "ES-Test",
      "payInfo": {
        "isAutoPay": 1,
        "isAutoRenew": 0,
        "payModel": 0,
        "period": 0
      },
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
hcloud CSS CreateCluster/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
