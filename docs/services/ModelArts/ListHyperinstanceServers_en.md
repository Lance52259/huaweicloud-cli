# ListHyperinstanceServers

This API is used to obtain the details about all Lite Server instances of a specified supernode under a user. This API is used in the following scenario: You need to view the status and configuration of all Lite Server instances under a specified supernode to manage resources. Before using this API, ensure that you have logged in to the system and have the permission to obtain the list of all node instances under a specified supernode. After this API is called, the system returns the list of all Lite Server instances under the specified supernode, including the instance ID, name, status, and creation time. If you do not have the required permission or have not logged in, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/hyperinstance/{{id}}/servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Lite Server supernode instance ID.
    **Constraints**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$.
    **Range**: N/A
    **Default Value**: N/A
  --limit
    optional    integer    query    **Definition**：Number of records on each page.
    **Constraints**：N/A
    **Range**：[10,20,50]
    **Default**：10
  --offset
    optional    integer    query    **Definition**：Start offset of the records on each page.
    **Constraints**：N/A
    **Range**：N/A
    **Default**：0
  --sort_dir
    optional    string    query    **Definition**：Sorting mode.
    **Constraints**：N/A
    **Range**：
    - ASC：ascending order.
    - DESC：descending order.
    **Default**：DESC
  --sort_key
    optional    string    query    **Definition**：Sorting field. Separate multiple fields with commas (,).
    **Constraints**：N/A
    **Range**：The value can contain a maximum of 128 characters. Letters, digits, hyphens (-), underscores (_), and commas (,) are allowed.
    **Default**：N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListHyperinstanceServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListHyperinstanceServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListHyperinstanceServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  current
    integer    **Definition**: Current page number.
    Value range: 1 to 2097152
  data.[N].create_at
    integer    **Definition**: Creation time.
    **Range**: N/A
  data.[N].update_at
    integer    **Definition**: Update time.
    **Range**: N/A
  data.[N].charging_mode
    string    **Definition**: Billing mode.
    **Range**:
    - [**COMMON**: both yearly/monthly and pay-per-use](tag:hc,hk)
    - **POST_PAID**: pay-per-use
    - [**PRE_PAID**: yearly/monthly](tag:hc,hk)
  data.[N].cloud_server.id
    string    **Definition**: Server resource ID or supernode's child node ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].cloud_server.type
    string    **Definition**: Lite Server server type.
    **Range**:
    - **BMS**: Bare Metal Server
    - **ECS**: Elastic Cloud Server
    - **HPS**: Supernode server
  data.[N].cloud_server.hps_id
    string    **Definition**: Server resource ID of the supernode's child node.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].cloud_server.hps_ecs_id
    string    **Definition**: Server resource ID of the supernode's child node.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].flavor
    string    **Definition**: Instance flavor name.
    **Range**: ^.{1,128}$
  data.[N].id
    string    **Definition**: Instance ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].key_pair_name
    string    **Definition**: Key pair name.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  data.[N].name
    string    **Definition**: Instance name.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  data.[N].order_id
    string    **Definition**: Order ID.
    **Range**: ^[a-zA-Z0-9]{1,64}$
  data.[N].status
    string    **Definition**: Instance status. Current running status of the instance, which is used to monitor the lifecycle and health status of the instance.
    **Range**:
    - **CREATE_FAILED**: Creating the instance failed.
    - **CREATING**: The instance is being created.
    - **DELETED**: The instance has been deleted.
    - **DELETE_FAILED**: Deleting the instance failed.
    - **DELETING**: The instance is being deleted.
    - **ERROR**: An error occurred.
    - **RUNNING**: The instance is running.
    - **STARTING**: The instance is being started.
    - **START_FAILED**: Starting the instance failed.
    - **STOPPED**: The instance has been stopped.
    - **STOPPING**: The instance is being stopped.
    - **STOP_FAILED**: Stopping the instance failed.
    - **REBOOTING**: The instance is being restarted.
    - **REBOOT_FAILED**: Restarting the instance failed.
    - **CHANGINGOS**: The OS is being changed.
    - **CHANGINGOS_FAILED**: Changing the OS failed.
    - **REINSTALLINGOS**: The OS is being reinstalled.
    - **REINSTALLINGOS_FAILED**: Reinstalling the OS failed.
  data.[N].vpc_id
    string    **Definition**: ID of the VPC where the instance is located.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].endpoints.[N].dev_service
    string    **Definition**: Method for accessing the notebook instance.
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
  data.[N].endpoints.[N].service
    string    **Definition**: Method for accessing the notebook instance.
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
  data.[N].endpoints.[N].uri
    string    **Definition**: Private IP address of the instance.
    **Range**: N/A
  data.[N].endpoints.[N].key_pair_names.[N]
    array<string>    **Definition**: List of SSH key pairs. You can set multiple key pairs to access an SSH instance at the same time.
  data.[N].endpoints.[N].extensions.{*}
    string    **Definition**: App-specific URL for accessing the remote development mode of the app. It includes extended configurations of the application. **key** indicates the name of the extended configuration, and **value** indicates the value of the extended configuration.
  data.[N].volumes.[N].size
    integer    **Definition**: EVS disk size, which is the storage space allocated to the system disk.
    **Constraints**: N/A
    **Range**: 100 to 1,024 GB
    **Default Value**: N/A
  data.[N].volumes.[N].type
    string    **Definition**: Storage type, which can be a system disk or data disk.
    **Constraints**: N/A
    **Range**
    - **ROOT**: system disk
    - **DATA**: data disk
    **Default Value**: N/A
  data.[N].volumes.[N].evs_type
    string    **Definition**: EVS disk type. Storage type of the EVS disk.
    **Constraints**: N/A
    **Range**
    - **ESSD**: extreme SSD
    - **GPSSD**: general-purpose SSD
    - **SAS**: high I/O EVS disk
    - **SATA**: common I/O EVS disk
    - **SSD**: ultra-high I/O EVS disk
    **Default Value**: N/A
  data.[N].volumes.[N].evs_id
    string    **Definition**: ID of the EVS disk.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].image.arch
    string    **Definition**: Architecture type of a server image.
    **Range**:
    - **ARM**
    - **X86**
  data.[N].image.image_id
    string    **Definition**: Server image ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].image.name
    string    **Definition**: Server image name. 
    **Constraints**: N/A
    **Range**: 1 to 256 characters
    **Default Value**: N/A
  data.[N].image.server_type
    string    **Definition**: Server type.
    **Range**:
    - **BMS**: BMS
    - **ECS**: ECS
    - **HPS**: supernode server
  data.[N].image.status
    string    **Definition**: Server image status.
    **Range**:
    - ACTIVE
    - INACTIVE
  data.[N].category
    string    **Definition**: Server type.
    **Range**:
    - [**HPS**: supernode server](tag:hc,hk)
    - [**SPOD**: full-cabinet server](tag:hc,hk)
    - [**SERVER**: single server](tag:hc,hk)
  data.[N].server_hps.id
    string    **Definition**: Lite Server supernode instance ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].server_hps.name
    string    **Definition**: Lite Server supernode name.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  data.[N].subnet_id
    string    **Parameter description**: ID of the subnet where the instance is located.
    ** Value range: **:^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$.
  pages
    integer    **Definition**: Total number of pages.
    Value range: 1 to 2097152
  size
    integer    **Definition**: Number of records on each page. Maximum number of instances returned on each page. The value of this parameter directly affects the amount of returned data. You can adjust the value to optimize the query performance or increase the information volume of a single request.
    **Range**: 1 to 1024
  total
    integer    **Definition**: Total number of records. Total number of instances that meet the search criteria. This field is used to learn the overall data scale.
    **Range**: 1 to 2147483647
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current": 1,
  "data": [
    {
      "charging_mode": "PRE_PAID",
      "cloud_server": {
        "id": "a9779885-3299-4bd7-8b4c-8a7e101859e8",
        "type": "ECS"
      },
      "create_at": 1785427152,
      "endpoints": [
        {
          "extensions": {
            "xxxx": "xxxx"
          },
          "key_pair_names": [
            "KeyPair_123",
            "KeyPair_124"
          ],
          "service": "SSH",
          "uri": "xxx.xxx.xxx.xxx"
        }
      ],
      "flavor": "modelarts.vm.cpu.2u",
      "id": "a9779885-3299-4bd7-8b4c-8a7e101859e7",
      "key_pair_name": "KeyPair_123",
      "name": "liteserver-123",
      "order_id": "CS26070709223100A",
      "update_at": 1785427152
    }
  ],
  "pages": 1,
  "size": 10,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
