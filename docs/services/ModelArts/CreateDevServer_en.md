# CreateDevServer

This API is used to create Lite Server ECSs, BMSs, and supernode servers. It is used when you need to quickly deploy and configure different types of server resources based on service requirements. Before calling this API, ensure that you have logged in to the system and have the permission to create Lite Servers. In addition, you need to provide required parameters, such as the server type, specifications, and network configuration. After the creation, the system returns the information about the created Lite Server instance, including the instance ID and status. If you do not have the required permission, the parameter settings are incorrect, or system resources are insufficient, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dev-servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    body    **Definition**: Server image ID.
    **Constraints**: N/A
    **Range**: The value must be a string of 36 characters in UUID format.
    **Default Value**: N/A
  --name
    required    string    body    **Definition**: Server name.
    **Constraints**: N/A
    **Range**: The value can contain 1 to 64 characters. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
    **Default Value**: N/A
  --network.security_group_id
    required    string    body    **Definition**: ID of the security group to which the server belongs. 
    **Constraints**: N/A
    **Range**: The value must be a string in UUID format.
    **Default Value**: N/A
  --network.subnet_id
    required    string    body    **Definition**: ID of the subnet where the server is located. 
    **Constraints**: N/A
    **Range**: The value must be a string in UUID format.
    **Default Value**: N/A
  --network.vpc_id
    required    string    body    **Definition**: ID of the VPC where the server is located. 
    **Constraints**: N/A
    **Range**: The value must be a string in UUID format.
    **Default Value**: N/A
  --admin_pass
    optional    string    body    **Definition**: Password used for logging in to the server. Select either **admin_pass** or **key_pair_name**. The password must:
    - Contain 8 to 26 characters.
    - Contain at least three of the following types: uppercase letters, lowercase letters, digits, and special characters (!@%-_=+[{}]:,./?).
    - Cannot be the username or the username spelled backwards.
    - Cannot contain root, administrator, or their reverse.
    **Constraints**: **admin_pass** and **key_pair_name** cannot exist at the same time.
    **Range**: The value must contain 8 to 26 characters and meet the preceding password rules.
    **Default Value**: N/A
  --arch
    optional    string    body    **Definition**: Architecture type of a server flavor.
    **Constraints**: N/A
    **Range**:
    - **X86**: The CPU architecture is x86.
    - **ARM**: The CPU architecture is Arm.
    **Default Value**: N/A
  --availability_zone
    optional    string    body    **Definition**: AZ where the server is located.
    **Constraints**: N/A
    **Range**: The value can contain 1 to 256 characters. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
    **Default Value**: N/A
  --charging_info.charging_mode
    optional    string    body    **Definition**: Payment type, which is the billing mode of the server.
    **Constraints**: N/A
    **Range**:
    - **COMMON**: Both yearly/monthly and pay-per-use are supported.
    - **POST_PAID**: postpaid charging mode
    - **PRE_PAID**: prepaid charging mode
    **Default Value**: N/A
  --charging_info.is_auto_pay
    optional    boolean    body    **Definition**: Specifies whether to enable automatic payment.
    **Constraints**: N/A
    **Range**:
    - **true**: The order will be automatically paid.
    - **false**: The order will not be automatically paid.
    **Default Value**: N/A
  --charging_info.is_auto_renew
    optional    boolean    body    **Definition**: Specifies whether to enable auto renewal.
    **Constraints**: N/A
    **Range**:
    - **true**: Auto renewal is enabled.
    - **false**: Auto renewal is not enabled.
    **Default Value**: N/A
  --charging_info.period_num
    optional    integer    body    **Definition**: Number of subscription periods.
    **Constraints**: N/A
    **Range**: **1** to **11**
    **Default Value**: N/A
  --charging_info.period_type
    optional    string    body    **Definition**: Subscription period type, which defines the time unit for the subscription period.
    **Constraints**: N/A
    **Range**:
    - **ABSOLUTE**
    - **DAY**
    - **HOUR**
    - **MONTH**
    - **WEEK**
    - **YEAR**
    **Default Value**: N/A
  --count
    optional    integer    body    **Definition**: Number of servers purchased at a time.
    **Constraints**: Supernodes are not supported.
    **Range**: 1 to 10.
    **Default Value**: N/A.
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
  --enterprise_project_id
    optional    string    body    **Definition**: Enterprise ID.
    **Constraints**: N/A
    **Range**: The value can contain 1 to 36 characters. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
    **Default Value**: N/A
  --flavor
    optional    string    body    **Definition**: Server flavor name.
    **Constraints**: Select either **flavor** or **resource_flavor**.
    **Range**: 1 to 128 characters.
    **Default Value**: N/A.
  --hps_cluster_id
    optional    string    body    **Definition**: Network information of the supernode cluster. This parameter is required only when a supernode is created.
    **Constraints**: This parameter is used only for creating HPS servers.
    **Range**: The value must be a string of 36 characters in UUID format.
    **Default Value**: N/A
  --key_pair_name
    optional    string    body    **Definition**: Key pair name used for logging in to the server. Select either **admin_pass** or **key_pair_name**. Note that supernodes can be created only using key pairs.
    **Constraints**: **admin_pass** and **key_pair_name** cannot exist at the same time.
    **Range**: The value can contain 1 to 64 characters. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
    **Default Value**: N/A
  --network.allowed_address_pairs.[N].ip_address
    optional    string    body    **Definition**
    IP address.
    **Constraints**
    - The value cannot be **0.0.0.0/0**.
    - Configure a dedicated security group for the port if **allowed_address_pairs** has a CIDR block with a netmask length less than 24.
    **Range**
    N/A
    **Default Value**
    N/A
  --network.allowed_address_pairs.[N].mac_address
    optional    string    body    **Definition**
    MAC address.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --network.hyper_cluster.hyper_cluster_subnet_id
    optional    string    body    **Definition**: Subnet ID of the HyperCluster.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --network.hyper_cluster.id
    optional    string    body    **Definition**: ID of the HyperCluster.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --network.hyper_group.id
    optional    string    body    **Definition**: Supernode group ID. This parameter is mandatory for A5 supernodes.
    **Constraints**: N/A
    **Range**: The value must be a string in UUID format.
    **Default Value**: N/A
  --network.ipv6_enable
    optional    boolean    body    **Definition**: Whether IPv6 is enabled when a server is created. 
    **Constraints**: N/A
    **Range**:
    - **true**: IPv6 is enabled.
    - **false**: IPv6 is disabled.
    **Default Value**: N/A
  --network.roce_id
    optional    string    body    **Definition**: RoCE network ID of the server. 
    **Constraints**: N/A
    **Range**: The value must be a string in UUID format.
    **Default Value**: N/A
  --resource_flavor
    optional    string    body    **Definition**: Server resource flavor name.
    **Constraints**: Select either **flavor** or **resource_flavor**.
    **Range**: The value can contain 1 to 256 characters. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed.
    **Default Value**: N/A.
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
  --server_type
    optional    string    body    **Definition**: Server type.
    **Constraints**: N/A
    **Range**:
    - **BMS**
    - **ECS**
    - **HPS**: supernode server
    **Default Value**: N/A
  --user_data
    optional    string    body    **Definition**
    Custom data to be injected into the instance during cloud server creation. Texts and text files can be injected.
    Example:
    Before Base64 encoding:
    * Linux server:
    ```bash
    #!/bin/bash
    echo user_test > /home/user.txt
    ```
    After Base64 encoding:
    * Linux server:
    ```bash
    IyEvYmluL2Jhc2gKZWNobyB1c2VyX3Rlc3QgPiAvaG9tZS91c2VyLnR4dA==
    ```
    For more information about user data injection, see [[Injecting User Data](https://support.huaweicloud.com/usermanual-ecs/en-us_topic_0032380449.html)](tag:hc)[[Injecting User Data](https://support.huaweicloud.com/intl/en-us/usermanual-ecs/en-us_topic_0032380449.html)](tag:hk)["Injecting User Data" in ECS User Guide](tag:fcs,hcso).
    You must be aware of the effects of **user_data**. You are responsible for the impact and risks.
    **Constraints**
    - The content of **user_data** must be encoded with Base64.
    - The maximum size of the content to be injected (before encoding) is 32 KB.
    
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateDevServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateDevServer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "admin_pass": "value",
    "arch": "value",
    "availability_zone": "value",
    "charging_info": {
      "charging_mode": "value",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value"
    },
    "count": 1,
    "data_volume": {
      "count": 1,
      "size": 1,
      "type": "value"
    },
    "enterprise_project_id": "value",
    "flavor": "value",
    "hps_cluster_id": "value",
    "image_id": "value",
    "key_pair_name": "value",
    "name": "value",
    "network": {
      "allowed_address_pairs": [
        {
          "ip_address": "value",
          "mac_address": "value"
        }
      ],
      "hyper_cluster": {
        "hyper_cluster_subnet_id": "value",
        "id": "value"
      },
      "hyper_group": {
        "id": "value"
      },
      "ipv6_enable": true,
      "roce_id": "value",
      "security_group_id": "value",
      "subnet_id": "value",
      "vpc_id": "value"
    },
    "resource_flavor": "value",
    "root_volume": {
      "size": 1,
      "type": "value"
    },
    "server_type": "value",
    "user_data": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateDevServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  create_at
    integer    **Definition**: Creation time.
    **Range**: N/A
  update_at
    integer    **Definition**: Update time.
    **Range**: N/A
  charging_mode
    string    **Definition**: Billing mode.
    **Range**:
    - [**COMMON**: both yearly/monthly and pay-per-use](tag:hc,hk)
    - **POST_PAID**: pay-per-use
    - [**PRE_PAID**: yearly/monthly](tag:hc,hk)
  cloud_server.id
    string    **Definition**: Server resource ID or supernode's child node ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  cloud_server.type
    string    **Definition**: Lite Server server type.
    **Range**:
    - **BMS**: Bare Metal Server
    - **ECS**: Elastic Cloud Server
    - **HPS**: Supernode server
  cloud_server.hps_id
    string    **Definition**: Server resource ID of the supernode's child node.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  cloud_server.hps_ecs_id
    string    **Definition**: Server resource ID of the supernode's child node.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  endpoints_response.[N].dev_service
    string    **Definition**: Supported services.
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
  endpoints_response.[N].extensions.{*}
    string    **Definition**: App-specific URL for accessing the remote development mode of the app. It includes extended configurations of the application.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  endpoints_response.[N].ssh_keys.[N]
    array<string>    **Definition**: List of SSH key pairs. You can set multiple key pairs to access an SSH instance at the same time.
    **Constraints**: N/A
    **Range**: 0 to 1,024 key pairs
    **Default Value**: N/A
  flavor
    string    **Definition**: Instance flavor name.
    **Range**: ^.{1,128}$
  id
    string    **Definition**: Instance ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  key_pair_name
    string    **Definition**: Key pair name.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  name
    string    **Definition**: Instance name.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  order_id
    string    **Definition**: Order ID.
    **Range**: ^[a-zA-Z0-9]{1,64}$
  status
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
  vpc_id
    string    **Definition**: ID of the VPC where the instance is located.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  endpoints.[N].dev_service
    string    **Definition**: Method for accessing the notebook instance.
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
  endpoints.[N].key_pair_names.[N]
    array<string>    **Definition**: List of SSH key pairs. You can set multiple key pairs to access an SSH instance at the same time.
  endpoints.[N].service
    string    **Definition**: Method for accessing the notebook instance.
    **Range**:
    - **NOTEBOOK**: You can access notebook instances using HTTPS.
    - **SSH**: You can remotely access notebook instances through SSH.
  endpoints.[N].uri
    string    **Definition**: Private IP address of the instance.
    **Range**: N/A
  volumes.[N].size
    integer    **Definition**: EVS disk size, which is the storage space allocated to the system disk.
    **Constraints**: N/A
    **Range**: 100 to 1,024 GB
    **Default Value**: N/A
  volumes.[N].type
    string    **Definition**: Storage type, which can be a system disk or data disk.
    **Constraints**: N/A
    **Range**
    - **ROOT**: system disk
    - **DATA**: data disk
    **Default Value**: N/A
  volumes.[N].evs_type
    string    **Definition**: EVS disk type. Storage type of the EVS disk.
    **Constraints**: N/A
    **Range**
    - **ESSD**: extreme SSD
    - **GPSSD**: general-purpose SSD
    - **SAS**: high I/O EVS disk
    - **SATA**: common I/O EVS disk
    - **SSD**: ultra-high I/O EVS disk
    **Default Value**: N/A
  volumes.[N].evs_id
    string    **Definition**: ID of the EVS disk.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  image.arch
    string    **Definition**: Architecture type of a server image.
    **Range**:
    - **ARM**
    - **X86**
  image.image_id
    string    **Definition**: Server image ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  image.name
    string    **Definition**: Server image name. 
    **Constraints**: N/A
    **Range**: 1 to 256 characters
    **Default Value**: N/A
  image.server_type
    string    **Definition**: Server type.
    **Range**:
    - **BMS**: BMS
    - **ECS**: ECS
    - **HPS**: supernode server
  image.status
    string    **Definition**: Server image status.
    **Range**:
    - ACTIVE
    - INACTIVE
  category
    string    **Definition**: Server type.
    **Range**:
    - [**HPS**: supernode server](tag:hc,hk)
    - [**SPOD**: full-cabinet server](tag:hc,hk)
    - [**SERVER**: single server](tag:hc,hk)
  server_hps.id
    string    **Definition**: Lite Server supernode instance ID.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  server_hps.name
    string    **Definition**: Lite Server supernode name.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  subnet_id
    string    **Parameter description**: ID of the subnet where the instance is located.
    ** Value range: **:^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "charging_mode": "PRE_PAID",
  "cloud_server": {
    "type": "ECS"
  },
  "create_at": 1699348284990,
  "flavor": "Si2.large.4",
  "id": "62383738-e52a-450a-9f84-f9e705402be8",
  "image": {
    "arch": "X86",
    "image_id": "c90fb553-2cdb-4b81-b56a-ef68812c6cf7",
    "name": "Ubuntu18.04_x86_64_CPU",
    "server_type": "ECS"
  },
  "name": "EI-evs-1107",
  "status": "CREATING",
  "update_at": 1699348285077
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
