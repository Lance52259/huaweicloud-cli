# CreateOrder

Creates an order.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/bundles/subscribe/order`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resources.[N].create_services.product_id
    required    string    body    Product ID.
    > - For details, see ListProduct: "GET  /v1/{*project_id*}/product".
  --resources.[N].create_services.root_volume.size
    required    integer    body    Disk capacity (a multiple of 10, in GB). Options:
    - System disk: **minLength**: 10; **maxLength**: 1024
    - Data disk: **minLength**: 10; **maxLength**: 32768.
  --resources.[N].create_services.root_volume.type
    required    string    body    Disk type. For details about how to obtain available disk types, see parameter **ListVolumeType**. Options:
    **ESSD**: Extreme SSD
    **SSD**: Ultra-high I/O
    **GPSSD**: General-purpose SSD
    **SAS**: High I/O
    **SATA**: Common I/O
  --resources.[N].create_services.server_group_id
    required    string    body    Server group ID, which is generated when a service group is created for a cloud application.
  --resources.[N].create_services.subnet_id
    required    string    body    Subnet ID.
  --resources.[N].create_services.vpc_id
    required    string    body    This parameter is transferred during the first registration of the LiteAS during automatic registration.
  --resources.[N].subscription_num
    required    integer    body    Subscription quantity.
  --type
    required    string    body    **createApps** (adding a cloud application).
  --resources.[N].add_volumes.service_id
    optional    string    body    Service ID.
  --resources.[N].add_volumes.volumes.[N].cluster_id
    optional    string    body    ID of the storage pool used by the ECS system disk.
  --resources.[N].add_volumes.volumes.[N].size
    optional    integer    body    Disk capacity (a multiple of 10, in GB). Options:
    - System disk: **minLength**: 10; **maxLength**: 1024
    - Data disk: **minLength**: 10; **maxLength**: 32768.
  --resources.[N].add_volumes.volumes.[N].type
    optional    string    body    Disk type. For details about how to obtain available disk types, see parameter **ListVolumeType**. Options:
    **ESSD**: Extreme SSD
    **SSD**: Ultra-high I/O
    **GPSSD**: General-purpose SSD
    **SAS**: High I/O
    **SATA**: Common I/O
  --resources.[N].cloud_service_console_url
    optional    string    body    URL displayed after payment.
  --resources.[N].create_services.availability_zone
    optional    string    body    AZ.
    > - Creating a cloud service in a specified AZ. If the AZ is not specified, a random AZ will be used.
    > - For details about AZs, see ListAvailabilityZone: "GET  /v1/{*project_id*}/availability-zone".
  --resources.[N].create_services.data_volumes.[N].cluster_id
    optional    string    body    ID of the storage pool used by the ECS system disk.
  --resources.[N].create_services.data_volumes.[N].size
    optional    integer    body    Disk capacity (a multiple of 10, in GB). Options:
    - System disk: **minLength**: 10; **maxLength**: 1024
    - Data disk: **minLength**: 10; **maxLength**: 32768.
  --resources.[N].create_services.data_volumes.[N].type
    optional    string    body    Disk type. For details about how to obtain available disk types, see parameter **ListVolumeType**. Options:
    **ESSD**: Extreme SSD
    **SSD**: Ultra-high I/O
    **GPSSD**: General-purpose SSD
    **SAS**: High I/O
    **SATA**: Common I/O
  --resources.[N].create_services.flavor_id
    optional    string    body    Specification ID.
  --resources.[N].create_services.nics.[N].ip_address
    optional    string    body    IP address.
  --resources.[N].create_services.nics.[N].subnet_id
    optional    string    body    ID of the NIC subnet.
  --resources.[N].create_services.os_type
    optional    string    body    OS type. Currently, only Windows is supported.
    - Linux
    - Windows
  --resources.[N].create_services.ou_name
    optional    string    body    OU name, which is used for connecting to the AD. An OU must be created in the AD in advance.
  --resources.[N].create_services.root_volume.cluster_id
    optional    string    body    ID of the storage pool used by the ECS system disk.
  --resources.[N].create_services.security_groups.[N].id
    optional    string    body    Security group ID.
  --resources.[N].create_services.security_groups.[N].name
    optional    string    body    Security group name.
  --resources.[N].create_services.service_type
    optional    string    body    Specifies the cloud service type. The value is fixed to **DEDICATED** for Workspace.
  --resources.[N].create_services.update_access_agent
    optional    boolean    body    Indicates whether to enable automatic HDA upgrade.
  --resources.[N].is_auto_renew
    optional    integer    body    Indicates whether the subscription is automatically renewed. **0**: no; **1**: yes.
  --resources.[N].period_num
    optional    integer    body    The number of subscription periods is greater than 0.
  --resources.[N].period_type
    optional    integer    body    Mandatory. There are multiple subscription period options. **2**: monthly; **3**: yearly; **4**: hourly (only for bandwidth add-on packages); **5**: absolute time (for supplemented resources such as EVS disks attached to ECSs); **6**: once-off (**chargingMode** set to **1**).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp CreateOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp CreateOrder --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "resources": [
      {
        "add_volumes": {
          "service_id": "string",
          "volumes": [
            {
              "cluster_id": "c950ee97-587c-4f24-8a74-3367e3da570f",
              "size": 10,
              "type": "SSD"
            }
          ]
        },
        "cloud_service_console_url": "http://10.*.*.0:8003/v1/{project_id}/bundles/services/create",
        "create_services": {
          "availability_zone": "cn-north-5a",
          "data_volumes": [
            {
              "cluster_id": "c950ee97-587c-4f24-8a74-3367e3da570f",
              "size": 10,
              "type": "SSD"
            }
          ],
          "flavor_id": "c3.large.4",
          "nics": [
            {
              "ip_address": "string",
              "subnet_id": "197c1aa4-2611-48bd-a3af-ac4ce2c17c4c"
            }
          ],
          "os_type": "Windows",
          "ou_name": "string",
          "product_id": "workspacehost.s.large2.p01",
          "root_volume": {
            "cluster_id": "c950ee97-587c-4f24-8a74-3367e3da570f",
            "size": 10,
            "type": "SSD"
          },
          "security_groups": [
            {
              "id": "string",
              "name": "string"
            }
          ],
          "server_group_id": "1",
          "service_type": "string",
          "subnet_id": "197c1aa4-2611-48bd-a3af-ac4ce2c17c4c",
          "update_access_agent": true,
          "vpc_id": "string"
        },
        "is_auto_renew": 1,
        "period_num": 3,
        "period_type": 3,
        "subscription_num": 3
      }
    ],
    "type": "createApps"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp CreateOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Order ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS23060117315YQ6Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
