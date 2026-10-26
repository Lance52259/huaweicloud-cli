# ScaleUpHyperinstance

This API is used to increase the resource capacity of a Lite Server supernode. It is used when you need to improve the performance of a Lite Server supernode to support more loads or process more data. Before using this API, ensure that you have logged in to the system and have the permission to expand the supernode capacity, and the specified supernode exists and is running. After the scale-out, the resource capacity of the supernode is adjusted based on the specified specifications. You can use the increased resources immediately. If you do not have the required permission to perform the operation, the specified supernode does not exist, the supernode has reached the maximum capacity, or the specified scale-out specifications are invalid, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dev-servers/hyperinstance/{{id}}/live-scale-up`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Lite Server supernode ID.
    **Constraints**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
    **Range**: N/A
    **Default Value**: N/A
  --flavor
    required    string    body    **Definition**: Server flavor name.
    **Constraints**: N/A
    **Range**: The value can contain 1 to 128 characters. Only letters, digits, and periods (.) are allowed.
    **Default Value**: N/A
  --image_id
    required    string    body    **Definition**: Server image ID.
    **Constraints**: N/A
    **Range**: The value must be a string of 36 characters in UUID format.
    **Default Value**: N/A
  --data_volume.count
    optional    integer    body    **Definition**: Number of data disks. Number of data disks allocated to an instance.
    **Constraints**: N/A
    **Range**: **1** to **8**
    **Default Value**: N/A
  --data_volume.size
    optional    integer    body    **Definition**: Data disk size. Storage space allocated to a data disk.
    **Constraints**: N/A
    **Range**: 100 to 32,768 GB
    **Default Value**: N/A
  --data_volume.type
    optional    string    body    **Definition**: System disk type, which indicates the storage type of the data disk.
    **Constraints**: N/A
    **Range**:
    - **ESSD**: extreme SSD
    - **GPSSD**: General-purpose SSD
    - **SAS**: high I/O EVS disk
    - **SATA**: common I/O EVS disk
    - **SSD**: ultra-high I/O EVS disk
    **Default Value**: N/A
  --key_pair_name
    optional    string    body    **Definition**: Key pair name used for logging in to the server. Select either **admin_pass** or **key_pair_name**. Note that supernodes can be created only using key pairs.
    **Constraints**: **admin_pass** and **key_pair_name** cannot exist at the same time.
    **Range**: The value can contain 1 to 64 characters. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
    **Default Value**: N/A
  --root_volume.size
    optional    integer    body    **Definition**: System disk size, which is the storage space allocated to the system disk.
    **Constraints**: N/A
    **Range**: 100 to 1,024 GB
    **Default Value**: N/A
  --root_volume.type
    optional    string    body    **Definition**: System disk type, which indicates the storage type of the system disk.
    **Constraints**: N/A
    **Range**:
    - **ESSD**: extreme SSD
    - **GPSSD**: General-purpose SSD
    - **SAS**: high I/O EVS disk
    - **SATA**: common I/O EVS disk
    - **SSD**: ultra-high I/O EVS disk
    **Default Value**: N/A
  --userdata
    optional    string    body    **Definition**:
    Custom data to be injected into the instance during cloud server creation. Texts and text files can be injected.
    Example:
    Before base64 encoding:
    * Linux server:
    ```bash
    #!/bin/bash
    echo user_test > /home/user.txt
    ```
    After base64 encoding:
    * Linux server:
    ```bash
    IyEvYmluL2Jhc2gKZWNobyB1c2VyX3Rlc3QgPiAvaG9tZS91c2VyLnR4dA==
    ```
    For more information about user data injection, see [Injecting User Data](https://support.huaweicloud.com/usermanual-ecs/zh-cn_topic_0032380449.html)](tag:hc)[[Injecting User Data](https://support.huaweicloud.com/intl/en-us/usermanual-ecs/en-us_topic_0032380449.html)]["Injecting User Data" in the ECS User Guide](tag:fcs,hcso).
    You must be aware of the effects of **user_data**. You are responsible for the impact and risks.
    **Constraints**:
    - The content of **user_data** must be encoded with Base64.
    - The maximum size of the content to be injected (before encoding) is 32K.
    
    **Range**: N/A.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ScaleUpHyperinstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ScaleUpHyperinstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data_volume": {
      "count": 1,
      "size": 1,
      "type": "value"
    },
    "flavor": "value",
    "image_id": "value",
    "key_pair_name": "value",
    "root_volume": {
      "size": 1,
      "type": "value"
    },
    "userdata": "value"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ScaleUpHyperinstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  create_at
    integer    **Definition**: Creation time.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  hps_cluster_id
    string    **Definition**: Network ID of the supernode cluster.
    **Constraints**: N/A
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
    **Default Value**: N/A
  hps_id
    string    **Definition**: Supernode ID.
    **Constraints**: N/A
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
    **Default Value**: N/A
  id
    string    **Definition**: Lite Server supernode ID.
    **Constraints**: N/A.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
    **Default Value**: N/A.
  name
    string    **Definition**: Instance name.
    **Constraints**: N/A
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
    **Default Value**: N/A
  order_id
    string    **Definition**: Order ID.
    **Constraints**: N/A
    **Range**: ^[a-zA-Z0-9]{1,64}$
    **Default Value**: N/A
  status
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
  servers.[N].create_at
    integer    **Definition**: Creation time.
    **Range**: N/A
  servers.[N].update_at
    integer    **Definition**: Update time.
    **Range**: N/A
  servers.[N].charging_mode
    string    **Definition**: Billing mode.
    **Range**:
    - [**COMMON**: both yearly/monthly and pay-per-use](tag:hc,hk)
    - **POST_PAID**: pay-per-use
    - [**PRE_PAID**: yearly/monthly](tag:hc,hk)
  servers.[N].cloud_server.id
    string    **Definition**: Server resource ID or supernode's child node ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  servers.[N].cloud_server.type
    string    **Definition**: Lite Server server type.
    **Range**:
    - **BMS**: Bare Metal Server
    - **ECS**: Elastic Cloud Server
    - **HPS**: Supernode server
  servers.[N].cloud_server.hps_id
    string    **Definition**: Server resource ID of the supernode's child node.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  servers.[N].cloud_server.hps_ecs_id
    string    **Definition**: Server resource ID of the supernode's child node.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  servers.[N].endpoints_response.[N].dev_service
    string    **Definition**: Supported services.
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
  servers.[N].endpoints_response.[N].extensions.{*}
    string    **Definition**: App-specific URL for accessing the remote development mode of the app. It includes extended configurations of the application.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  servers.[N].endpoints_response.[N].ssh_keys.[N]
    array<string>    **Definition**: List of SSH key pairs. You can set multiple key pairs to access an SSH instance at the same time.
    **Constraints**: N/A
    **Range**: 0 to 1,024 key pairs
    **Default Value**: N/A
  servers.[N].flavor
    string    **Definition**: Instance flavor name.
    **Range**: ^.{1,128}$
  servers.[N].id
    string    **Definition**: Instance ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  servers.[N].key_pair_name
    string    **Definition**: Key pair name.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  servers.[N].name
    string    **Definition**: Instance name.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  servers.[N].order_id
    string    **Definition**: Order ID.
    **Range**: ^[a-zA-Z0-9]{1,64}$
  servers.[N].status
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
  servers.[N].vpc_id
    string    **Definition**: ID of the VPC where the instance is located.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  servers.[N].endpoints.[N].dev_service
    string    **Definition**: Method for accessing the notebook instance.
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
  servers.[N].endpoints.[N].key_pair_names.[N]
    array<string>    **Definition**: List of SSH key pairs. You can set multiple key pairs to access an SSH instance at the same time.
  servers.[N].endpoints.[N].service
    string    **Definition**: Method for accessing the notebook instance.
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
  servers.[N].endpoints.[N].uri
    string    **Definition**: Private IP address of the instance.
    **Range**: N/A
  servers.[N].volumes.[N].size
    integer    **Definition**: EVS disk size, which is the storage space allocated to the system disk.
    **Constraints**: N/A
    **Range**: 100 to 1,024 GB
    **Default Value**: N/A
  servers.[N].volumes.[N].type
    string    **Definition**: Storage type, which can be a system disk or data disk.
    **Constraints**: N/A
    **Range**
    - **ROOT**: system disk
    - **DATA**: data disk
    **Default Value**: N/A
  servers.[N].volumes.[N].evs_type
    string    **Definition**: EVS disk type. Storage type of the EVS disk.
    **Constraints**: N/A
    **Range**
    - **ESSD**: extreme SSD
    - **GPSSD**: general-purpose SSD
    - **SAS**: high I/O EVS disk
    - **SATA**: common I/O EVS disk
    - **SSD**: ultra-high I/O EVS disk
    **Default Value**: N/A
  servers.[N].volumes.[N].evs_id
    string    **Definition**: ID of the EVS disk.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  servers.[N].image.arch
    string    **Definition**: Architecture type of a server image.
    **Range**:
    - **ARM**
    - **X86**
  servers.[N].image.image_id
    string    **Definition**: Server image ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  servers.[N].image.name
    string    **Definition**: Server image name. 
    **Constraints**: N/A
    **Range**: 1 to 256 characters
    **Default Value**: N/A
  servers.[N].image.server_type
    string    **Definition**: Server type.
    **Range**:
    - **BMS**: BMS
    - **ECS**: ECS
    - **HPS**: supernode server
  servers.[N].image.status
    string    **Definition**: Server image status.
    **Range**:
    - ACTIVE
    - INACTIVE
  servers.[N].category
    string    **Definition**: Server type.
    **Range**:
    - [**HPS**: supernode server](tag:hc,hk)
    - [**SPOD**: full-cabinet server](tag:hc,hk)
    - [**SERVER**: single server](tag:hc,hk)
  servers.[N].server_hps.id
    string    **Definition**: Lite Server supernode instance ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  servers.[N].server_hps.name
    string    **Definition**: Lite Server supernode name.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  servers.[N].subnet_id
    string    **Parameter description**: ID of the subnet where the instance is located.
    ** Value range: **:^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$.
  update_at
    integer    **Definition**: Creation time.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
