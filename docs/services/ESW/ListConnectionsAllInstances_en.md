# ListConnectionsAllInstances

This API is used to query all the Layer 2 connections created by a tenant.

- Service: ESW (ESW)
- API Version: v3
- Request: `GET /v3/{{project_id}}/l2cg/connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    optional    string    query    - **Definition**: ID of a Layer 2 connection. Each Layer 2 connection comes with an ID, which uniquely identifies the Layer 2 connection.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  --instance_id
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
    optional    string    query    - **Definition**: Layer 2 connection name.
    - **Constraints**:
        - The value can contain 1 to 64 characters.
        - The value can contain letters, digits, underscores (_), hyphens (-), and periods (.).
    - **Range**: N/A
    - **Default value**: N/A
  --virsubnet_id
    optional    string    query    - **Definition**: ID of the Layer 2 subnet associated with the Layer 2 connection.
    - **Constraints**:
        - You need to use the IDs of the subnets that you can manage. The ID is the value of network ID in the subnet details.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  --vpc_id
    optional    string    query    - **Definition**: ID of the VPC where the enterprise switch is created.
    - **Constraints**:
        - You need to use the IDs of the VPCs that you can manage.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ESW ListConnectionsAllInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ESW ListConnectionsAllInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "instance_id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "virsubnet_id": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ESW ListConnectionsAllInstances --cli-profile=profileName --cli-jsonInput=request.json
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
  connections.[N].fixed_ips.[N]
    array<string>    - **Definition**: Active and standby interface IP addresses used by the enterprise switch in the local Layer 2 subnet.
    - **Constraints**: The value is a string list. You can configure two strings in the standard IPv4 format. The IP address must be in the CIDR block of the Layer 2 subnet.
    - **Range**: N/A
    - **Default value**: N/A
  connections.[N].id
    string    - **Definition**: ID of a Layer 2 connection.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  connections.[N].instance_id
    string    - **Definition**: Unique ID of the enterprise switch.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  connections.[N].name
    string    - **Definition**: Layer 2 connection name.
    - **Constraints**:
        - The value can contain 1 to 64 characters.
        - The value can contain letters, digits, underscores (_), hyphens (-), and periods (.).
    - **Range**: N/A
    - **Default value**: N/A
  connections.[N].project_id
    string    - **Definition**: ID of the project to which the enterprise switch belongs.
    - **Constraints**: N/A
    - **Range**: N/A
    - **Default value**: N/A
  connections.[N].remote_infos.[N].segmentation_id
    integer    - **Definition**: The tunnel ID of the Layer 2 connection, also the VXLAN network identifier (VNI).
    - **Constraints**: The value must be the same as the VNI configured for the remote VXLAN.
    - **Range**: 1 to 16777216
    - **Default value**: N/A
  connections.[N].remote_infos.[N].tunnel_ip
    string    - **Definition**: The remote tunnel IP address of the enterprise switch.
    - **Constraints**: The value cannot conflict with an existing subnet IP address.
    - **Range**: A standard IPv4 address, for example, 192.168.1.1.
    - **Default value**: N/A
  connections.[N].remote_infos.[N].tunnel_port
    integer    - **Definition**: The remote tunnel port of the Layer 2 connection.
    - **Constraints**: N/A
    - **Range**: 4789
    - **Default value**: N/A
  connections.[N].remote_infos.[N].tunnel_type
    string    - **Definition**: The tunnel protocol type of the enterprise switch.
    - **Constraints**: N/A
    - **Range**: **vxlan**
    - **Default value**: N/A
  connections.[N].status
    string    - **Definition**: Status of the Layer 2 connection.
    - **Constraints**: N/A
    - **Range**:
        - **pending**: The Layer 2 connection is being created.
        - **connected**: The Layer 2 connection is connected.
        - **disconnect**: The Layer 2 connection is disconnected.
        - **failed**: Failed to create the Layer 2 connection.
        - **abnormal**: The Layer 2 connection is abnormal.
    - **Default value**: N/A
  connections.[N].virsubnet_id
    string    - **Definition**: ID of the Layer 2 subnet associated with the Layer 2 connection.
    - **Constraints**:
        - You need to use the IDs of the subnets that you can manage. The ID is the network ID in the subnet details.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  connections.[N].vpc_id
    string    - **Definition**: ID of the VPC where the enterprise switch is created.
    - **Constraints**:
        - You need to use the IDs of the VPCs that you can manage.
        - The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  connections.[N].created_at
    string    - **Definition**: Time when the Layer 2 connection was created.
    - **Constraints**: The value is a UTC time in the format of yyyy-MM-ddTHH:mm:ss.
    - **Range**: N/A
    - **Default value**: N/A
  connections.[N].updated_at
    string    - **Definition**: Time when the Layer 2 connection was updated.
    - **Constraints**: The value is a UTC time in the format of yyyy-MM-ddTHH:mm:ss.
    - **Range**: N/A
    - **Default value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connections": [
    {
      "created_at": "2025-06-24T06:09:03Z",
      "fixed_ips": [
        "192.168.1.170",
        "192.168.1.140"
      ],
      "id": "9cb4f6bd-89a0-4633-b53e-c333b8c9277f",
      "instance_id": "16b2eea7-5935-445d-8410-083b7064b939",
      "name": "l2conn-ba19",
      "project_id": "88104fcc62a640bfa0a0bf687607621c",
      "remote_infos": [
        {
          "segmentation_id": 6790,
          "tunnel_ip": "192.168.4.202",
          "tunnel_port": 4789,
          "tunnel_type": "vxlan"
        }
      ],
      "status": "disconnect",
      "updated_at": "2025-08-22T02:30:50Z",
      "virsubnet_id": "7ef08d1e-6e82-4133-9147-5dde6a50ee90",
      "vpc_id": "41829b5e-66c0-4928-a3d4-f4570ce81d8f"
    },
    {
      "created_at": "2025-08-22T02:53:04Z",
      "fixed_ips": [
        "192.168.1.158",
        "192.168.1.42"
      ],
      "id": "d5a0c32d-e52d-48d8-8afb-ee9975618ba3",
      "instance_id": "a14aa233-3ac1-4218-8d85-b168a6c1b6df",
      "name": "l2conn-89a4",
      "project_id": "88104fcc62a640bfa0a0bf687607621c",
      "remote_infos": [
        {
          "segmentation_id": 9732,
          "tunnel_ip": "192.168.0.76",
          "tunnel_port": 4789,
          "tunnel_type": "vxlan"
        }
      ],
      "status": "disconnect",
      "updated_at": "2025-08-22T02:53:18Z",
      "virsubnet_id": "be272d7a-5111-451a-af8b-09b673b1a7e9",
      "vpc_id": "a36e12f4-b490-4b85-bf41-dc61f8f4f4d7"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "9cb4f6bd-89a0-4633-b53e-c333b8c9277f"
  },
  "request_id": "d3301f85b4951cce72aa30e6deae7022"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
