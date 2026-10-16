# ListInstances

This API is used to obtain the CBH instance list of the current account.

- Service: CBH (CBH)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cbs/instance/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    optional    integer    query    CBH instance ID. This parameter is mandatory only when you want to query details of a single instance.
  --limit
    optional    string    query    Maximum number of records that can be returned for a query. Value range: 1 to 1,000 (default).
  --offset
    optional    string    query    Start offset (index position). Default value: 0. It means the query starts from the record whose index is 0. Min. value: 0.
```

## Examples

```bash
hcloud CBH ListInstances/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    The total number of CBH instances.
  instance.[N].name
    string    CBH instance name.
  instance.[N].server_id
    string    ID of the server where the CBH instance is deployed..
  instance.[N].instance_id
    string    CBH instance ID.
  instance.[N].alter_permit
    boolean    Whether the CBH instance can be expanded.
    - **true**: Yes
    - **false**: No
  instance.[N].enterprise_project_id
    string    Project ID.
  instance.[N].period_num
    string    Number of subscription periods of a CBH instance.
  instance.[N].start_time
    string    Start time of the CBH instance, in timestamp format.
  instance.[N].end_time
    string    End time of the CBH instance, in timestamp format.
  instance.[N].created_time
    string    Time when the CBH instance was created, in UTC format.
  instance.[N].upgrade_time
    integer    Upgrade schedule of the CBH instance, in the format of timestamp.
  instance.[N].update
    string    Whether the CBH instance can be upgraded. 
    - **OLD**: The current version is the latest one.
    - **NEW**: Can be upgraded.
    - **CROSS_OS**: Can be upgraded to any later versions.
    - **ROLLBACK**: Can be rolled back.
  instance.[N].bastion_version
    string    Current version of the CBH instance.
  instance.[N].az_info.region
    string    ID of the AZ where the CBH instance locates.
  instance.[N].az_info.zone
    string    ID of the AZ where the CBH instance locates. (In primary/standby mode, the ID of the AZ where the primary instance locates is required.)
  instance.[N].az_info.availability_zone_display
    string    AZ where the CBH instance locates. (In primary/standby mode, the ID of the AZ where the primary instance locates is required. Name)
  instance.[N].az_info.slave_zone
    string    AZ where the standby CBH instance locates.
  instance.[N].az_info.slave_zone_display
    string    AZ where the standby CBH instance locates.
  instance.[N].status_info.status
    string    CBH instance status 
    - **SHOUTOFF**: Closed
    - **ACTIVE**: Running
    - **DELETING**: Deleting
    - **BUILD**: Creating
    - **DELETED**: Deleting
    - **ERROR**: Faulty
    - **HAWAIT**: Waiting for the standby node to be created
    - **FROZEN**: Frozen
    - **UPGRADING**: Upgrading
    - **UNPAID**: Pending Payment
    - **RESIZE**: Changing specifications
    - **DILATATION**: Expanding capacity
    - **HA**: Configuring HA
  instance.[N].status_info.task_status
    string    CBH instance status. 
    - powering-on: Started
    - powering-off: Stopped
    - rebooting: Rebooting
    - delete_wait: Deleting
    - frozen: Frozen
    - NO_TASK: Running
    - unfrozen: Unfrozen 
    - alter: Changing
    - updating: Upgrading
    - configuring-ha: Configuring HA
    - data-migrating: Migrating data
    - rollback: Rolling back to the previous version.
    - traffic-switchover: Traffic switching
  instance.[N].status_info.create_instance_status
    string    Status of a CBH instance during instance creation.
    - **Waiting for payment**: Waiting for payment
    - **creating-network**: Creating a network.
    - **creating-server**: Creating the service.
    - **tranfering-horizontal-network**: Establishing network connections.
    - **adding-policy-route**: Adding a routing policy.
    - **configing-dns**: Configuring DNS.
    - **starting-cbs-service**: The service is running.
    - **setting-init-conf**: Initializing
    - **buying-EIP**: Buying an EIP.
  instance.[N].status_info.instance_status
    string    CBH instance status. 
    - **building**: Creating
    - **deleting**: Deleting
    - **deleted**: Deleted
    - **unpaid**: Unpaid
    - **upgrading**: Upgrading
    - **resizing**: Resizing
    - **abnormal**: Abnormal
    - **error**: Faulty
    - **ok**: Normal
  instance.[N].status_info.instance_description
    string    CBH instance description.
  instance.[N].status_info.fail_reason
    string    Instance creation failure causes.
  instance.[N].resource_info.specification
    string    CBH instance specifications.
  instance.[N].resource_info.order_id
    string    Order ID.
  instance.[N].resource_info.resource_id
    string    CBH instance ID, in the UUID format.
  instance.[N].resource_info.data_disk_size
    number    Size of the data disk for the CBH instance, in TB.
  instance.[N].resource_info.disk_resource_id.[N]
    array<string>    ID of the data disk for the CBH instance.
  instance.[N].network.vip
    string    Floating IP address of the CBH instance (This field is returned when the instance is deployed in primary/standby mode.)
  instance.[N].network.web_port
    string    Port used for accessing the CBH instance with a web browser.
  instance.[N].network.public_ip
    string    EIP bound to the CBH instance.
  instance.[N].network.public_id
    string    ID of the EIP bound to the CBH instance, in the UUID format.
  instance.[N].network.private_ip
    string    Private IP address of the CBH instance
  instance.[N].network.vpc_id
    string    ID of the VPC where the CBH instance locates.
  instance.[N].network.subnet_id
    string    ID of the subnet where the CBH instance locates.
  instance.[N].network.security_group_id
    string    ID of the Security group where the CBH instance locates.
  instance.[N].ha_info.ha_id
    string    IDs of the primary and standby instances.
  instance.[N].ha_info.instance_type
    string    Instance type. The value can be: 
    - **master**: Primary instance
    - **slave**: Standby instance
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance": [
    {
      "alter_permit": false,
      "az_info": {
        "availability_zone_display": "AZ 1",
        "region": "cn-north-7",
        "slave_zone": "cn-north-7b",
        "slave_zone_display": "AZ 2",
        "zone": "cn-north-7a"
      },
      "bastion_version": "3.3.49.0",
      "created_time": "2023-08-17 12:05:02.0",
      "end_time": 1694966399000,
      "enterprise_project_id": "0",
      "ha_info": {
        "ha_id": "332",
        "instance_type": "master"
      },
      "instance_id": "5473",
      "name": "CBH-e2b4",
      "network": {
        "private_ip": "192.168.0.190",
        "public_id": "56220ed7-0f75-4d42-85c4-013d5414c81c",
        "public_ip": "100.xx.xx.1",
        "security_group_id": "02dcf62d-b84d-4a14-aad3-c310f2ceea55",
        "subnet_id": "dd08a6a9-ced7-484b-ace6-1b821854a772",
        "vip": "192.168.0.228",
        "vpc_id": "03211ecf-697e-4306-a7a0-6e939bf948de",
        "web_port": "443"
      },
      "period_num": "1,2",
      "resource_info": {
        "data_disk_size": 200,
        "disk_resource_id": [],
        "order_id": "CS2308171141G8C14",
        "resource_id": "c7a07a7f-e5ee-49cf-8355-aee46c5a4fcf",
        "specification": "cbh.basic.5"
      },
      "server_id": "760aeee4-9916-436a-8854-837a9ae94b2b",
      "start_time": 1692245215000,
      "status_info": {
        "create_instance_status": "NO_TASK",
        "fail_reason": "No FailReason Now",
        "instance_description": ",2023-08-21 15:19:07,{\"d_usage\":\"0.30\",\"m_usage\":\"43.66\",\"c_usage\":\"1.00\",\"session_count\":\"0\"",
        "instance_status": "ok",
        "status": "ACTIVE",
        "task_status": "NO_TASK"
      },
      "update": false
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "description": "Incorrect request parameters.",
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
  "description": "Not CBH instances found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
