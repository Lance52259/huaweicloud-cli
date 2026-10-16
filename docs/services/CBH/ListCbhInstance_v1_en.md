# ListCbhInstance

This API is used to query the list of CBH instances.

- Service: CBH (CBH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cbs/instance/list`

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
hcloud CBH ListCbhInstance/v1 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of CBH instances
  quotaDetail.zh_cn
    string    Quota description.
  quotaDetail.en_us
    string    Quota description.
  quotaDetail.remaining
    integer    Remaining quota.
  instance.[N].publicip
    string    EIP bound to the CBH instance. By default, null is returned.
  instance.[N].expTime
    string    CBH instance expiration time.
  instance.[N].startTime
    string    Time the CBH instance starts, in the format of timestamp
  instance.[N].endTime
    string    Time the CBH instance stopped, in the format of timestamp
  instance.[N].releaseTime
    string    Time the CBH instance was released, in the format of timestamp
  instance.[N].name
    string    CBH instance name
  instance.[N].instanceId
    string    CBH instance ID, in the UUID format.
  instance.[N].privateIp
    string    Private IP address of the CBH instance
  instance.[N].taskStatus
    string    CBH instance task status.
  instance.[N].status
    string    CBH instance status
  instance.[N].created
    string    Time the CBH instance is created. The time must be UTC time.
  instance.[N].region
    string    Region where the CBH instance locates.
  instance.[N].zone
    string    AZ where the CBH instance locates.
  instance.[N].availability_zone_display
    string    AZ where the CBH instance locates.
  instance.[N].vpcId
    string    ID of the VPC where the CBH instance locates.
  instance.[N].subnetId
    string    ID of the subnet where the CBH instance locates.
  instance.[N].securityGroupId
    string    ID of the Security group where the CBH instance locates.
  instance.[N].specification
    string    CBH instance specifications.
  instance.[N].update
    string    Whether the CBH instance image can be upgraded. 
    - **NEW**: The image can be upgraded.
    - **OLD**: The image cannot be upgraded.
  instance.[N].createinstanceStatus
    string    Statuses of the CBH instance creation task. 
    - **Waiting for payment**: Waiting for payment
    - **creating-network**: Creating the network
    - **creating-server**: Creating the instance
    - **tranfering-horizontal-network**: Establishing the connection
    - **adding-policy-route**: Adding a routing policy
    - **configing-dns**: Configuring DNS
    - **starting-cbs-service**: Running
    - **setting-init-conf**: Initiating
    - **buying-EIP**: Purchasing an EIP
  instance.[N].failReason
    string    CBH instance creation failure causes.
  instance.[N].instanceKey
    string    CBH instance key.
  instance.[N].orderId
    string    Order ID.
  instance.[N].periodNum
    string    The number of subscription cycles.
  instance.[N].resourceId
    string    CBH instance ID, in the UUID format.
  instance.[N].bastion_type
    string    CBH instance type. 
    -**OEM**
  instance.[N].alterPermit
    string    Whether the CBH instance can be upgraded. 
    - **1**: Enable capacity expansion.
    - **0**: Disable capacity expansion.
  instance.[N].publicId
    string    ID of the EIP bound to the CBH instance, in the UUID format.
  instance.[N].bastionVersion
    string    Current version of the CBH instance image.
  instance.[N].newBastionVersion
    string    CBH instance image that can be upgraded.
  instance.[N].instanceStatus
    string    CBH instance status 
    - **building**: Creating
    - **deleting**: Deleting
    - **deleted**: Deleted
    - **unpaid**: Unpaid
    - **upgrading**: Upgrading
    - **resizing**: Resizing
    - **abnormal**: Abnormal
    - **error**: Faulty
    - **ok**: Normal
  instance.[N].instanceDescription
    string    CBH instance status description.
  instance.[N].slaveZone
    string    AZ of the standby CBH instance. By default, null is returned.
  instance.[N].enterpriseProjectId
    string    ID of the enterprise project that the CBH instance belongs to.
  instance.[N].instanceType
    string    CBH instance type. 
    - **null**: The default value is null for the single-node deployment.
    - **master**: The primary CBH instance in HA scenarios.
    - **slave**: The standby CBH instance in HA scenarios.
  instance.[N].haId
    string    HA ID of the CBH instance. 
    - By default, null is returned for the single-node deployment.
    - HA ID.
  instance.[N].slaveZoneDisplay
    string    AZ where the standby CBH instance is deployed. 
    null is returned for the CBH instance in single-node deployment or the standby CBH instance in HA scenarios.
  instance.[N].webPort
    string    Port used for accessing the CBH instance with a web browser.
  instance.[N].vip
    string    Floating IP address of the CBH instance
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance": [
    {
      "alterPermit": "1",
      "availability_zone_display": "AZ 3",
      "bastionVersion": "3.3.41.0",
      "bastion_type": "OEM",
      "created": "2022-12-02 00:04:42.0",
      "createinstanceStatus": "starting-cbs-service",
      "endTime": "1672675199000",
      "enterpriseProjectId": "0",
      "expTime": "14",
      "failReason": "No FailReason Now",
      "haId": null,
      "instanceDescription": "LoadBalance service error!,2022-12-19 17:14:30,{\"d_usage\":\"0.80\",\"m_usage\":\"30.04\",\"c_usage\":\"0.62\",\"session_count\":\"0\"",
      "instanceId": "f7854c8d-9bbc-4970-8b7d-6ed8280f6bfe",
      "instanceKey": "6771",
      "instanceStatus": "error",
      "instanceType": null,
      "name": "CBH-8a80",
      "newBastionVersion": "3.3.40.1",
      "orderId": "CS22120200031TOLA",
      "periodNum": "1,2",
      "privateIp": "192.168.0.67",
      "publicId": "",
      "publicip": "null",
      "region": "cn-north-4",
      "releaseTime": "1675267199000",
      "resourceId": "01903dfb-11fc-4ae4-8bff-bca51d11ad92",
      "securityGroupId": "c5564ac2-bdcf-4e45-b892-92c2ae79ecd9",
      "slaveZone": null,
      "slaveZoneDisplay": null,
      "specification": "cbh.basic.50",
      "startTime": "1669911490000",
      "status": "SHUTOFF",
      "subnetId": "a86217e6-a96d-4803-ae5c-b57da6811249",
      "taskStatus": "NO_TASK",
      "update": "OLD",
      "vip": null,
      "vpcId": "279e8217-4a8a-4d83-8fd9-b8f14d47170b",
      "webPort": "443",
      "zone": "cn-north-4c"
    }
  ],
  "quotaDetail": null,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "description": "The request parameter is invalid.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "CBH instances not found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
