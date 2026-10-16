# StartHyperinstance

This API is used to start a Lite Server supernode that has been created but is not running. It is used when you need to start a Lite Server supernode for development or testing. Before using this API, ensure that the Lite Server supernode has been created and is stopped, and you have the permission to start the supernode. After the startup, the supernode enters the running state, and you can access and use the services provided by the server. If the Lite Server supernode does not exist, is in the running state, or you do not have the operation permission, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/dev-servers/hyperinstance/{{id}}/start`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Lite Server supernode ID. **Constraints**: N/A **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$ **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts StartHyperinstance --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "create_at": 1737100086697,
  "hps_cluster_id": "6fba954e-0d5e-4abf-9d54-f344d1de4eaa",
  "hps_id": "451163c7-1f69-45e3-b6fa-b0dbee766767",
  "id": "b41f61ed-fc38-4a84-a65c-35dae14acbc0",
  "name": "lite server-hps-60b2",
  "order_id": "CS2501171547LQEI9",
  "servers": [
    {
      "category": "HPS",
      "charging_mode": "PRE_PAID",
      "cloud_server": {
        "hps_id": "451163c7-1f69-45e3-b6fa-b0dbee766767",
        "id": "5ed6f141-4872-481b-b917-16b6c7b9366c",
        "type": "HPS"
      },
      "create_at": 1737100086698,
      "endpoints": [
        {
          "uri": "10.1.0.76"
        }
      ],
      "flavor": "kat3ne-16.96xlarge.8.800t.matrix-kf",
      "id": "be6c8c8a-0322-4e90-9f51-f3639462aa87",
      "image": {
        "image_id": "59e58c02-8c52-42eb-87a9-3eb0a14d3343"
      },
      "key_pair_name": "KeyPair-de42",
      "name": "lite server-hps-60b2-2",
      "order_id": "CS2501171547LQEI9",
      "server_hps": {
        "id": "b41f61ed-fc38-4a84-a65c-35dae14acbc0",
        "name": "lite server-hps-60b2"
      },
      "status": "STARTING",
      "subnet_id": "018a995b-29af-4140-b396-939d9c80a92b",
      "update_at": 1737342598459,
      "vpc_id": "7980ccf4-44d0-42cc-a844-42e035379a38"
    },
    {
      "category": "HPS",
      "charging_mode": "PRE_PAID",
      "cloud_server": {
        "hps_id": "451163c7-1f69-45e3-b6fa-b0dbee766767",
        "id": "cb8f5e9d-85b0-4cd7-ad30-cd06f05f5869",
        "type": "HPS"
      },
      "create_at": 1737100086697,
      "endpoints": [
        {
          "uri": "10.1.0.64"
        }
      ],
      "flavor": "kat3ne-16.96xlarge.8.800t.matrix-kf",
      "id": "24988d23-a7d9-4210-bba4-e945a4c2cf28",
      "image": {
        "image_id": "59e58c02-8c52-42eb-87a9-3eb0a14d3343"
      },
      "key_pair_name": "KeyPair-de42",
      "name": "lite server-hps-60b2-1",
      "order_id": "CS2501171547LQEI9",
      "server_hps": {
        "id": "b41f61ed-fc38-4a84-a65c-35dae14acbc0",
        "name": "lite server-hps-60b2"
      },
      "status": "STARTING",
      "subnet_id": "018a995b-29af-4140-b396-939d9c80a92b",
      "update_at": 1737193168118,
      "vpc_id": "7980ccf4-44d0-42cc-a844-42e035379a38"
    }
  ],
  "status": "ACTIVE",
  "update_at": 1737185971586
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
