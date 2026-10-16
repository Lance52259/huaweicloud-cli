# RebootDevServer

This API is used to restart a running Lite Server instance. It is used when you need to restart a specified Lite Server instance to apply configuration changes, solve running problems, or maintain the system. Before using this API, ensure that the Lite Server instance has been created and is running, and you have the permission to restart the instance. After the restart, the Lite Server instance restarts and enters the running state. You can continue to use the services provided by the instance. If the Lite Server instance does not exist or is stopped, or you do not have the required permission, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/dev-servers/{{id}}/reboot`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Lite Server instance ID. **Constraints**: N/A **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$ **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts RebootDevServer --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "category": "HPS",
  "charging_mode": "PRE_PAID",
  "cloud_server": {
    "hps_id": "d4837700-0fb9-4597-93aa-5d43919e470e",
    "id": "2e83f8d5-f0b4-4cd8-b02d-0de0b3be0b43",
    "type": "HPS"
  },
  "create_at": 1733379035379,
  "endpoints": [
    {
      "service": "SSH",
      "uri": "10.1.0.0"
    }
  ],
  "flavor": "kat3ne-8-800t.48xlarge.8.matrix",
  "id": "dab50b58-a5c9-4322-bc60-376ed45c0b80",
  "image": {
    "arch": "ARM",
    "image_id": "32c85a96-1627-4328-8825-58a68dd09a60",
    "name": "HCE_HPS",
    "server_type": "HPS"
  },
  "key_pair_name": "KeyPair-de42",
  "name": "lite server",
  "order_id": "CS2412051410VT1C8",
  "server_hps": {
    "id": "a2aaa100-d348-4830-9aca-3a8ccfb72021",
    "name": "lite server"
  },
  "status": "REBOOTING",
  "update_at": 1733385707806,
  "vpc_id": "7980ccf4-44d0-42cc-a844-42e035379a38"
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
