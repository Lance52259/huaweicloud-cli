# ListHyperinstances

This API is used to obtain details about all Lite Server supernode instances of a user. It is used when you need to view the configuration, status, and usage of all supernode instances. Before using this API, ensure that you have logged in to the system and have the permission to query supernode instances. After the query, the API returns details about all supernode instances, including the instance ID, OS, status, and resource usage. If you do not have the required permission or the system does not have supernode instances, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/hyperinstance`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**: Number of records on each page
    **Constraints**: N/A
    **Range**: [1, 1024]
    **Default Value**: **10**
  --offset
    optional    integer    query    **Definition**: Start offset of the records on each page
    **Constraints**: N/A
    **Range**: [0, 2147483647]
    **Default Value**: N/A
  --sort_dir
    optional    string    query    **Definition**: Sorting mode
    **Constraints**: N/A
    **Range**: Enums:
    	 - **ASC**: ascending order
    	 - **DESC**: descending order
    **Default Value**: N/A
  --sort_key
    optional    string    query    **Definition**: Sorting field
    **Constraints**: N/A
    **Range**: Enums:
    	 - **createTime**: sorting by creation time (default value)
    	 - **updateTime**: sorting by update time
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListHyperinstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListHyperinstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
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
hcloud ModelArts ListHyperinstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  current
    integer    **Definition**: Current page number.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  data.[N].create_at
    integer    **Definition**: Creation time.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  data.[N].hps_cluster_id
    string    **Definition**: Network ID of the supernode cluster.
    **Constraints**: N/A
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
    **Default Value**: N/A
  data.[N].hps_id
    string    **Definition**: Supernode ID.
    **Constraints**: N/A
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
    **Default Value**: N/A
  data.[N].id
    string    **Definition**: Lite Server supernode ID.
    **Constraints**: N/A.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
    **Default Value**: N/A.
  data.[N].name
    string    **Definition**: Instance name.
    **Constraints**: N/A
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
    **Default Value**: N/A
  data.[N].order_id
    string    **Definition**: Order ID.
    **Constraints**: N/A
    **Range**: ^[a-zA-Z0-9]{1,64}$
    **Default Value**: N/A
  data.[N].status
    string    **Definition**: Supernode instance status.
    **Constraints**: N/A
    **Range**:
    - **PROVISIONING**: The request for creating a supernode has been accepted, but the supernode is still being created.
    - **ACTIVE**: The supernode is active and its resources can be used.
    - **ERROR**: The supernode fails to be created.
    - **REIMAGING**: The OS of the supernode is being changed.
    - **TERMINATING**: Resources are being released.
    - **TERMINATED**: The supernode resources have been released and are no longer available.
    **Default Value**: N/A
  data.[N].servers.[N].create_at
    integer    **Definition**: Creation time.
    **Range**: N/A
  data.[N].servers.[N].update_at
    integer    **Definition**: Update time.
    **Range**: N/A
  data.[N].servers.[N].charging_mode
    string    **Definition**: Billing mode.
    **Range**:
    - [**COMMON**: both yearly/monthly and pay-per-use](tag:hc,hk)
    - **POST_PAID**: pay-per-use
    - [**PRE_PAID**: yearly/monthly](tag:hc,hk)
  data.[N].servers.[N].cloud_server.id
    string    **Definition**: Server resource ID or supernode's child node ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].servers.[N].cloud_server.type
    string    **Definition**: Lite Server server type.
    **Range**:
    - **BMS**: Bare Metal Server
    - **ECS**: Elastic Cloud Server
    - **HPS**: Supernode server
  data.[N].servers.[N].cloud_server.hps_id
    string    **Definition**: Server resource ID of the supernode's child node.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].servers.[N].cloud_server.hps_ecs_id
    string    **Definition**: Server resource ID of the supernode's child node.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].servers.[N].endpoints_response.[N].dev_service
    string    **Definition**: Supported services.
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
  data.[N].servers.[N].endpoints_response.[N].extensions.{*}
    string    **Definition**: App-specific URL for accessing the remote development mode of the app. It includes extended configurations of the application.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  data.[N].servers.[N].endpoints_response.[N].ssh_keys.[N]
    array<string>    **Definition**: List of SSH key pairs. You can set multiple key pairs to access an SSH instance at the same time.
    **Constraints**: N/A
    **Range**: 0 to 1,024 key pairs
    **Default Value**: N/A
  data.[N].servers.[N].flavor
    string    **Definition**: Instance flavor name.
    **Range**: ^.{1,128}$
  data.[N].servers.[N].id
    string    **Definition**: Instance ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].servers.[N].key_pair_name
    string    **Definition**: Key pair name.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  data.[N].servers.[N].name
    string    **Definition**: Instance name.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  data.[N].servers.[N].order_id
    string    **Definition**: Order ID.
    **Range**: ^[a-zA-Z0-9]{1,64}$
  data.[N].servers.[N].status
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
  data.[N].servers.[N].vpc_id
    string    **Definition**: ID of the VPC where the instance is located.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].servers.[N].endpoints.[N].dev_service
    string    **Definition**: Method for accessing the notebook instance.
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
  data.[N].servers.[N].endpoints.[N].key_pair_names.[N]
    array<string>    **Definition**: List of SSH key pairs. You can set multiple key pairs to access an SSH instance at the same time.
  data.[N].servers.[N].endpoints.[N].service
    string    **Definition**: Method for accessing the notebook instance.
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
  data.[N].servers.[N].endpoints.[N].uri
    string    **Definition**: Private IP address of the instance.
    **Range**: N/A
  data.[N].servers.[N].volumes.[N].size
    integer    **Definition**: EVS disk size, which is the storage space allocated to the system disk.
    **Constraints**: N/A
    **Range**: 100 to 1,024 GB
    **Default Value**: N/A
  data.[N].servers.[N].volumes.[N].type
    string    **Definition**: Storage type, which can be a system disk or data disk.
    **Constraints**: N/A
    **Range**
    - **ROOT**: system disk
    - **DATA**: data disk
    **Default Value**: N/A
  data.[N].servers.[N].volumes.[N].evs_type
    string    **Definition**: EVS disk type. Storage type of the EVS disk.
    **Constraints**: N/A
    **Range**
    - **ESSD**: extreme SSD
    - **GPSSD**: general-purpose SSD
    - **SAS**: high I/O EVS disk
    - **SATA**: common I/O EVS disk
    - **SSD**: ultra-high I/O EVS disk
    **Default Value**: N/A
  data.[N].servers.[N].volumes.[N].evs_id
    string    **Definition**: ID of the EVS disk.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].servers.[N].image.arch
    string    **Definition**: Architecture type of a server image.
    **Range**:
    - **ARM**
    - **X86**
  data.[N].servers.[N].image.image_id
    string    **Definition**: Server image ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].servers.[N].image.name
    string    **Definition**: Server image name. 
    **Constraints**: N/A
    **Range**: 1 to 256 characters
    **Default Value**: N/A
  data.[N].servers.[N].image.server_type
    string    **Definition**: Server type.
    **Range**:
    - **BMS**: BMS
    - **ECS**: ECS
    - **HPS**: supernode server
  data.[N].servers.[N].image.status
    string    **Definition**: Server image status.
    **Range**:
    - ACTIVE
    - INACTIVE
  data.[N].servers.[N].category
    string    **Definition**: Server type.
    **Range**:
    - [**HPS**: supernode server](tag:hc,hk)
    - [**SPOD**: full-cabinet server](tag:hc,hk)
    - [**SERVER**: single server](tag:hc,hk)
  data.[N].servers.[N].server_hps.id
    string    **Definition**: Lite Server supernode instance ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  data.[N].servers.[N].server_hps.name
    string    **Definition**: Lite Server supernode name.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  data.[N].servers.[N].subnet_id
    string    **Parameter description**: ID of the subnet where the instance is located.
    ** Value range: **:^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$.
  data.[N].update_at
    integer    **Definition**: Creation time.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  pages
    integer    **Definition**: Total number of pages.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  size
    integer    **Definition**: Number of records on each page.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  total
    integer    **Definition**: Total number of records.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current": 0,
  "data": [
    {
      "create_at": 1731055875839,
      "hps_cluster_id": "42669b79-da2f-4482-ad40-22f50442c9e7",
      "hps_id": "33806b62-1c7b-4781-8d2c-411a042b86b8",
      "id": "b4beacb6-4380-448c-a218-daa82cf03f5d",
      "name": "lite server-hps",
      "order_id": "CS2411081650G9B6Z",
      "servers": [
        {
          "charging_mode": "PRE_PAID",
          "cloud_server": {
            "hps_id": "33806b62-1c7b-4781-8d2c-411a042b86b8",
            "id": "50208d41-749e-4bce-95a9-47a850925d4e",
            "type": "HPS"
          },
          "create_at": 1731055875840,
          "endpoints": [
            {
              "service": "SSH",
              "uri": "10.1.0.98"
            }
          ],
          "flavor": "kat3ne-8.48xlarge.8.800t.matrix",
          "id": "278d70a9-2049-450a-bf6d-db02fe9f6634",
          "image": {
            "image_id": "86496e41-87c4-4779-9007-4f8f5c2a208f"
          },
          "key_pair_name": "KeyPair-hps",
          "name": "lite server-hps-1",
          "order_id": "CS2411081650G9B6Z",
          "server_hps": {
            "id": "b4beacb6-4380-448c-a218-daa82cf03f5d",
            "name": "lite server-hps"
          },
          "status": "RUNNING",
          "update_at": 1731209918651,
          "vpc_id": "7980ccf4-44d0-42cc-a844-42e035379a38"
        }
      ],
      "status": "ACTIVE",
      "update_at": 1731209918651
    }
  ],
  "pages": 1,
  "size": 10,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
