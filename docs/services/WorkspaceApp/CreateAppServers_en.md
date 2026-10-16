# CreateAppServers

API for creating an ECS.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-servers/actions/create`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --product_id
    required    string    body    Product ID
    > - For details, see ListProduct: "GET /v1/{*project_id*}/product".
  --root_volume.size
    required    integer    body    Disk capacity (a multiple of 10, in GB). Options:
    - System disk: **minLength**: 10; **maxLength**: 1024
    - Data disk: **minLength**: 10; **maxLength**: 32768.
  --root_volume.type
    required    string    body    Disk type. For details about how to obtain available disk types, see parameter **ListVolumeType**. Options:
    **ESSD**: Extreme SSD
    **SSD**: Ultra-high I/O
    **GPSSD**: General-purpose SSD
    **SAS**: High I/O
    **SATA**: Common I/O
  --server_group_id
    required    string    body    Unique ID of a server group.
  --subnet_id
    required    string    body    ID of the NIC subnet.
  --subscription_num
    required    integer    body    Number of subscriptions.
  --type
    required    string    body    Type of the cloud service to be created. Option: **createApps**, which indicates cloud application.
  --vpc_id
    required    string    body    VPC ID
  --availability_zone
    optional    string    body    AZ.
    > - [Creates the service in a specified AZ. If no AZ is specified, a randomly selected AZ will be used.](tag:HW) [Creates the service in a specified AZ.](tag:HCS)
    > - [For details about AZs, see ListAvailabilityZone: "GET  /v1/{project_id}/availability-zone".](tag:HW) [For details about AZs, see ListAvailabilityZone: "GET  /v1/{project_id}/availability-zone/summary".](tag:HCS)
  --create_server_extend_param.charging_mode
    optional    string    body    Billing mode. Options:
    **prePaid**: yearly/monthly
    **postPaid**: pay-per-use
  --create_server_extend_param.is_auto_pay
    optional    boolean    body    Whether the order is automatically or manually paid. This parameter is available if **chargingMode** is set to **prePaid**.
    > - **true**: automatic payment
    > - **false** (default if empty): manual payment
  --create_server_extend_param.is_auto_renew
    optional    boolean    body    Whether to enable automatic renewal. Options:
    >- **false** (default if empty): disable
    >- **true**: enable
  --create_server_extend_param.period_num
    optional    integer    body    Number of subscription periods, which is a positive integer. This parameter is required when **chargingMode** is set to **prePaid**.
    > - If **periodType** is **2** (monthly), the value ranges from 1 to 9.
    > - If **periodType** is **3** (yearly), the value ranges from 1 to 3.
  --create_server_extend_param.period_type
    optional    integer    body    Period type. The value **2** indicates monthly and **3** indicates yearly. This parameter must be specified when **chargingMode** is set to **prePaid**.
  --flavor_id
    optional    string    body    Specification ID.
  --nics.[N].ip_address
    optional    string    body    IP address.
  --nics.[N].subnet_id
    optional    string    body    ID of the NIC subnet.
  --os_type
    optional    string    body    OS type. Only Windows is supported.
  --ou_name
    optional    string    body    OU name, which is used for connecting to the AD. An OU must be created in the AD in advance.
  --root_volume.cluster_id
    optional    string    body    ID of the storage pool used by the ECS system disk.
  --scheduler_hints.dedicated_host_id
    optional    string    body    Workspace host ID.
  --scheduler_hints.tenancy
    optional    string    body    Type.
  --update_access_agent
    optional    boolean    body    Indicates whether to enable automatic HDA upgrade.
```

## Examples

1. Run `hcloud WorkspaceApp CreateAppServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp CreateAppServers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "availability_zone": "value",
    "create_server_extend_param": {
      "charging_mode": "value",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": 1
    },
    "flavor_id": "value",
    "nics": [
      {
        "ip_address": "value",
        "subnet_id": "value"
      }
    ],
    "os_type": "value",
    "ou_name": "value",
    "product_id": "value",
    "root_volume": {
      "cluster_id": "value",
      "size": 1,
      "type": "value"
    },
    "scheduler_hints": {
      "dedicated_host_id": "value",
      "tenancy": "value"
    },
    "server_group_id": "value",
    "subnet_id": "value",
    "subscription_num": 1,
    "type": "value",
    "update_access_agent": true,
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp CreateAppServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    [A **job_id** is returned after the pay-per-use application streaming server creation starts, and can be used for querying the task status.](tag:HW) [A **job_id** is returned after the pay-per-use application streaming server creation starts, and can be used for querying the task status.](tag:HCS)
  order_id
    string    Order ID, which is returned after the yearly/monthly ECS creation starts.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "575768277444198400",
  "order_id": "CS2310081912FP1MC"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
