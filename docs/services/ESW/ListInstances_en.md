# ListInstances

This API is used to query the details about all the enterprise switches.

- Service: ESW (ESW)
- API Version: v3
- Request: `GET /v3/{{project_id}}/l2cg/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    string    query    - **Definition**: Description of the enterprise switch.
    - **Constraints**:
        - The value can contain 0 to 255 characters.
        - Angle brackets (<>) are not allowed.
    - **Range**: N/A
    - **Default value**: N/A
  --id
    optional    string    query    - **Definition**: ID of an enterprise switch. Each enterprise switch comes with an ID, which uniquely identifies the enterprise switch.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  --limit
    optional    integer    query    - **Definition**: Number of records returned on each page.
    - **Constraints**: **limit** must be used together with **marker**. For details, see the description of **marker**.
    - **Value range**: 0 to 2^31 – 1
    - **Default value**: 2000
  --marker
    optional    string    query    - **Definition**: A resource ID for pagination query, indicating that the query starts from the next record of the specified resource ID.
    - **Constraints**: **marker** must be used together with **limit**.
        - If parameters **marker** and **limit** are not specified, all resource records on the first page will be returned.
        - If **marker** is not specified and **limit** is set to **10**, the first 10 resource records will be returned.
        - If **marker** is set to the resource ID of the tenth record and **limit** is set to **10**, the 11th to 20th resource records will be returned.
        - If **marker** is set to the resource ID of the tenth record and **limit** is not specified, the 11th to 2000th resource records will be returned (the default value of **limit** is **2000**).
    - **Range**: N/A
    - **Default value**: N/A
  --name
    optional    string    query    - **Definition**: Name of the enterprise switch.
    - **Constraints**:
        - The value can contain 1 to 64 characters.
        - The value can contain letters, digits, underscores (_), hyphens (-), and periods (.).
    - **Range**: N/A
    - **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ESW ListInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ESW ListInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ESW ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    - **Definition**: Unique request ID.
    - **Constraints**: The value is in the UUID format.
    - **Range**: N/A
    - **Default value**: N/A
  page_info.next_marker
    string    - **Definition**: The last record on the current page. The parameter **next_marker** does not exist on the last page.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  page_info.previous_marker
    string    - **Definition**: ID of the resource from which the pagination query starts. If the parameter is left blank, only resources on the first page are queried.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  page_info.current_count
    integer    - **Definition**: Total number of records on the current page.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  instances.[N].id
    string    - **Definition**: Unique ID of the enterprise switch.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  instances.[N].name
    string    - **Definition**: Name of the enterprise switch.
    - **Constraints**:
        - The value can contain 1 to 64 characters.
        - The value can contain letters, digits, underscores (_), hyphens (-), and periods (.).
    - **Range**: N/A
    - **Default value**: N/A
  instances.[N].project_id
    string    - **Definition**: ID of the project to which the enterprise switch belongs.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  instances.[N].region
    string    - **Definition**: ID of the region where the enterprise switch is created.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  instances.[N].flavor_ref
    string    - **Definition**: Enterprise switch flavors.
    - **Constraints**: N/A
    - **Range**: For details, see the response of the flavor list API.
    - **Default value**: N/A
  instances.[N].ha_mode
    string    - **Definition**: HA mode of the enterprise switch.
    - **Constraints**: Currently, only **ha** is supported.
    - **Range**: **ha**
    - **Default value**: N/A
  instances.[N].status
    string    - **Definition**: Status of the enterprise switch.
    - **Constraints**: N/A
    - **Range**:
        - **active**: The enterprise switch is running.
        - **failed**: Failed to create the enterprise switch.
        - **abnormal**: The enterprise switch is abnormal.
        - **build**: The enterprise switch is being created.
        - **frozen**: The enterprise switch is frozen.
    - **Default value**: N/A
  instances.[N].created_at
    string    - **Definition**: Time when the enterprise switch was created.
    - **Constraints**: The value is a UTC time in the format of yyyy-MM-ddTHH:mm:ss.
    - **Range**: N/A
    - **Default value**: N/A
  instances.[N].updated_at
    string    - **Definition**: Time when the enterprise switch was updated.
    - **Constraints**: The value is a UTC time in the format of yyyy-MM-ddTHH:mm:ss.
    - **Range**: N/A
    - **Default value**: N/A
  instances.[N].description
    string    - **Definition**: Description of the enterprise switch.
    - **Constraints**:
        - The value can contain 0 to 255 characters.
        - Angle brackets (<>) are not allowed.
    - **Range**: N/A
    - **Default value**: N/A
  instances.[N].tunnel_info.vpc_id
    string    - **Definition**: ID of the VPC where the enterprise switch is created.
    - **Constraints**:
        - You need to use the IDs of the VPCs that you can manage.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  instances.[N].tunnel_info.virsubnet_id
    string    - **Definition**: ID of the tunnel subnet where the enterprise switch is located.
    - **Constraints**:
        - You need to use the IDs of the subnets that you can manage. The ID is the network ID in the subnet details.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  instances.[N].tunnel_info.tunnel_ip
    string    - **Definition**: Local tunnel IP address of the enterprise switch.
    - **Constraints**: The value cannot conflict with an existing subnet IP address.
    - **Range**: A standard IPv4 address, for example, 192.168.1.1.
    - **Default value**: N/A
  instances.[N].tunnel_info.tunnel_port
    integer    - **Definition**: Tunnel port of the enterprise switch.
    - **Constraints**: N/A
    - **Range**: 4789
    - **Default value**: N/A
  instances.[N].tunnel_info.tunnel_type
    string    - **Definition**: The tunnel protocol type of the enterprise switch.
    - **Constraints**: N/A
    - **Range**: **vxlan**
    - **Default value**: N/A
  instances.[N].charge_infos.charge_mode
    string    - **Definition**: Billing mode.
    - **Constraints**: N/A
    - **Range**: **postPaid**, indicates the pay-per-use billing mode. 
    - **Default value**: N/A
  instances.[N].availability_zones.primary
    string    - **Definition**: AZ where the default active node of the enterprise switch is located.
    - **Constraints**: The value can contain 1 to 128 characters.
    - **Range**: ID of the AZ in the current region.
    - **Default value**: N/A
  instances.[N].availability_zones.standby
    string    - **Definition**: AZ where the default standby node of the enterprise switch is located.
    - **Constraints**: The value can contain 1 to 128 characters.
    - **Range**: ID of the AZ in the current region.
    - **Default value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "availability_zones": {
        "primary": "cn-southwest-242a",
        "standby": "cn-southwest-242a"
      },
      "charge_infos": {
        "charge_mode": "postPaid"
      },
      "created_at": "2025-05-27T09:12:50Z",
      "flavor_ref": "l2cg.small.ha",
      "ha_mode": "ha",
      "id": "a14aa233-3ac1-4218-8d85-b168a6c1b6df",
      "name": "esw-offline-inter",
      "project_id": "88104fcc62a640bfa0a0bf687607621c",
      "region": "cn-southwest-242",
      "status": "active",
      "tunnel_info": {
        "tunnel_ip": "192.168.4.202",
        "tunnel_port": 4789,
        "tunnel_type": "vxlan",
        "virsubnet_id": "fb9dee2e-88eb-4fa8-b698-e089d29a56ee",
        "vpc_id": "a36e12f4-b490-4b85-bf41-dc61f8f4f4d7"
      },
      "updated_at": "2025-07-26T04:57:15Z"
    },
    {
      "availability_zones": {
        "primary": "cn-southwest-242a",
        "standby": "cn-southwest-242a"
      },
      "charge_infos": {
        "charge_mode": "postPaid"
      },
      "created_at": "2025-05-20T07:51:52Z",
      "flavor_ref": "l2cg.small.ha",
      "ha_mode": "ha",
      "id": "16b2eea7-5935-445d-8410-083b7064b939",
      "name": "esw-online-update",
      "project_id": "88104fcc62a640bfa0a0bf687607621c",
      "region": "cn-southwest-242",
      "status": "active",
      "tunnel_info": {
        "tunnel_ip": "192.168.0.76",
        "tunnel_port": 4789,
        "tunnel_type": "vxlan",
        "virsubnet_id": "71f74174-c3fb-4929-9207-a4256b19e280",
        "vpc_id": "41829b5e-66c0-4928-a3d4-f4570ce81d8f"
      },
      "updated_at": "2025-07-28T08:29:14Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "a14aa233-3ac1-4218-8d85-b168a6c1b6df"
  },
  "request_id": "ca8bd3285faf5a0e600cc9e66032b4b9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
