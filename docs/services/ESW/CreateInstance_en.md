# CreateInstance

This API is used to create an enterprise switch. This is an asynchronous API. After the request for creating an enterprise switch is delivered, the job ID and instance ID are returned. You need to call the [API for querying the job status](ListResourceJobs.xml) to query the job execution status.

- Service: ESW (ESW)
- API Version: v3
- Request: `POST /v3/{{project_id}}/l2cg/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance.availability_zones.primary
    required    string    body    - **Definition**: AZ where the default active node of the enterprise switch is located.
    - **Constraints**: The value can contain 1 to 128 characters.
    - **Range**: ID of the AZ in the current region.
    - **Default value**: N/A
  --instance.availability_zones.standby
    required    string    body    - **Definition**: AZ where the default standby node of the enterprise switch is located.
    - **Constraints**: The value can contain 1 to 128 characters.
    - **Range**: ID of the AZ in the current region.
    - **Default value**: N/A
  --instance.charge_infos.charge_mode
    required    string    body    - **Definition**: Billing mode.
    - **Constraints**: N/A
    - **Range**: **postPaid**, indicates the pay-per-use billing mode. 
    - **Default value**: N/A
  --instance.flavor_ref
    required    string    body    - **Definition**: Enterprise switch flavors.
    - **Constraints**: N/A
    - **Range**: For details, see the response of the flavor list API.
    - **Default value**: N/A
  --instance.ha_mode
    required    string    body    - **Definition**: HA mode of the enterprise switch.
    - **Constraints**: Currently, only **ha** is supported.
    - **Range**: **ha**
    - **Default value**: N/A
  --instance.name
    required    string    body    - **Definition**: Name of the enterprise switch.
    - **Constraints**:
        - The value can contain 1 to 64 characters.
        - The value can contain letters, digits, underscores (_), hyphens (-), and periods (.).
    - **Range**: N/A
    - **Default value**: N/A
  --instance.tunnel_info.virsubnet_id
    required    string    body    - **Definition**: ID of the tunnel subnet where the enterprise switch is located.
    - **Constraints**:
        - You need to use the IDs of the subnets that you can manage. The ID is the network ID in the subnet details.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  --instance.tunnel_info.vpc_id
    required    string    body    - **Definition**: ID of the VPC where the enterprise switch is created.
    - **Constraints**:
        - You need to use the IDs of the VPCs that you can manage.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  --instance.description
    optional    string    body    - **Definition**: Description of the enterprise switch.
    - **Constraints**:
        - The value can contain 0 to 255 characters.
        - Angle brackets (<>) are not allowed.
    - **Range**: N/A
    - **Default value**: N/A
  --instance.tunnel_info.tunnel_ip
    optional    string    body    - **Definition**: Tunnel IP address of the enterprise switch.
    - **Constraints**: The value cannot conflict with an existing subnet IP address.
    - **Range**: A standard IPv4 address, for example, 192.168.1.1.
    - **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ESW CreateInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ESW CreateInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance": {
      "availability_zones": {
        "primary": "az1",
        "standby": "az2"
      },
      "charge_infos": {
        "charge_mode": "string"
      },
      "description": "string",
      "flavor_ref": "l2cg.small.ha",
      "ha_mode": "ha",
      "name": "1234",
      "tunnel_info": {
        "tunnel_ip": "string",
        "virsubnet_id": "string",
        "vpc_id": "string"
      }
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ESW CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    - **Definition**: Unique request ID.
    - **Constraints**: The value is in the UUID format.
    - **Range**: N/A
    - **Default value**: N/A
  instance.id
    string    - **Definition**: Unique ID of the enterprise switch.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  instance.name
    string    - **Definition**: Name of the enterprise switch.
    - **Constraints**:
        - The value can contain 1 to 64 characters.
        - The value can contain letters, digits, underscores (_), hyphens (-), and periods (.).
    - **Range**: N/A
    - **Default value**: N/A
  instance.project_id
    string    - **Definition**: ID of the project to which the enterprise switch belongs.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  instance.region
    string    - **Definition**: ID of the region where the enterprise switch is created.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  instance.flavor_ref
    string    - **Definition**: Enterprise switch flavors.
    - **Constraints**: N/A
    - **Range**: For details, see the response of the flavor list API.
    - **Default value**: N/A
  instance.ha_mode
    string    - **Definition**: HA mode of the enterprise switch.
    - **Constraints**: Currently, only **ha** is supported.
    - **Range**: **ha**
    - **Default value**: N/A
  instance.status
    string    - **Definition**: Status of the enterprise switch.
    - **Constraints**: N/A
    - **Range**:
        - **active**: The enterprise switch is running.
        - **failed**: Failed to create the enterprise switch.
        - **abnormal**: The enterprise switch is abnormal.
        - **build**: The enterprise switch is being created.
        - **frozen**: The enterprise switch is frozen.
    - **Default value**: N/A
  instance.created_at
    string    - **Definition**: Time when the enterprise switch was created.
    - **Constraints**: The value is a UTC time in the format of yyyy-MM-ddTHH:mm:ss.
    - **Range**: N/A
    - **Default value**: N/A
  instance.updated_at
    string    - **Definition**: Time when the enterprise switch was updated.
    - **Constraints**: The value is a UTC time in the format of yyyy-MM-ddTHH:mm:ss.
    - **Range**: N/A
    - **Default value**: N/A
  instance.description
    string    - **Definition**: Description of the enterprise switch.
    - **Constraints**:
        - The value can contain 0 to 255 characters.
        - Angle brackets (<>) are not allowed.
    - **Range**: N/A
    - **Default value**: N/A
  instance.tunnel_info.vpc_id
    string    - **Definition**: ID of the VPC where the enterprise switch is created.
    - **Constraints**:
        - You need to use the IDs of the VPCs that you can manage.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  instance.tunnel_info.virsubnet_id
    string    - **Definition**: ID of the tunnel subnet where the enterprise switch is located.
    - **Constraints**:
        - You need to use the IDs of the subnets that you can manage. The ID is the network ID in the subnet details.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  instance.tunnel_info.tunnel_ip
    string    - **Definition**: Local tunnel IP address of the enterprise switch.
    - **Constraints**: The value cannot conflict with an existing subnet IP address.
    - **Range**: A standard IPv4 address, for example, 192.168.1.1.
    - **Default value**: N/A
  instance.tunnel_info.tunnel_port
    integer    - **Definition**: Tunnel port of the enterprise switch.
    - **Constraints**: N/A
    - **Range**: 4789
    - **Default value**: N/A
  instance.tunnel_info.tunnel_type
    string    - **Definition**: The tunnel protocol type of the enterprise switch.
    - **Constraints**: N/A
    - **Range**: **vxlan**
    - **Default value**: N/A
  instance.charge_infos.charge_mode
    string    - **Definition**: Billing mode.
    - **Constraints**: N/A
    - **Range**: **postPaid**, indicates the pay-per-use billing mode. 
    - **Default value**: N/A
  instance.availability_zones.primary
    string    - **Definition**: AZ where the default active node of the enterprise switch is located.
    - **Constraints**: The value can contain 1 to 128 characters.
    - **Range**: ID of the AZ in the current region.
    - **Default value**: N/A
  instance.availability_zones.standby
    string    - **Definition**: AZ where the default standby node of the enterprise switch is located.
    - **Constraints**: The value can contain 1 to 128 characters.
    - **Range**: ID of the AZ in the current region.
    - **Default value**: N/A
  job_id
    string    - **Definition**: Unique job ID.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "instance": {
    "availability_zones": {
      "primary": "az2",
      "standby": "az1"
    },
    "charge_infos": {
      "charge_mode": "postPaid"
    },
    "created_at": "2025-07-28T03:45:05Z",
    "flavor_ref": "l2cg.small.ha",
    "ha_mode": "ha",
    "id": "87fea8df-3e0d-473a-a1bd-e6a76157f4ce",
    "name": "esw-88d4",
    "project_id": "dd9e484e058b48e18b820948dcbd480e",
    "region": "cn-north-213",
    "status": "build",
    "tunnel_info": {
      "tunnel_ip": "192.168.7.95",
      "tunnel_port": 4789,
      "tunnel_type": "vxlan",
      "virsubnet_id": "6c32956f-eb3a-4521-8b83-d5a2d5f9b978",
      "vpc_id": "6ae030de-f630-476e-8284-7bcfbd94929d"
    },
    "updated_at": "2025-07-28T03:45:05Z"
  },
  "job_id": "9bd12abc-17ba-4e40-9484-f4e97ee7ff59",
  "request_id": "2f1bdab599c96eb0b47a5e99ba9574bb"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
