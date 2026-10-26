# ListConnections

This API is used to query the Layer 2 connections associated with an enterprise switch.

- Service: ESW (ESW)
- API Version: v3
- Request: `GET /v3/{{project_id}}/l2cg/instances/{{instance_id}}/connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    - **Definition**: Unique ID of an enterprise switch.
    - **Constraints**: The value is in the UUID format with hyphens (-).
    - **Range**: N/A
    - **Default value**: N/A
  --id
    optional    string    query    - **Definition**: ID of a Layer 2 connection. Each Layer 2 connection comes with an ID, which uniquely identifies the Layer 2 connection.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ESW ListConnections --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ESW ListConnections --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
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
hcloud ESW ListConnections --cli-profile=profileName --cli-jsonInput=request.json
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
      "created_at": "2025-07-28T08:22:21Z",
      "fixed_ips": [
        "192.168.0.116",
        "192.168.0.96"
      ],
      "id": "b6eb65d0-0079-4432-86b9-60a066fe21d4",
      "instance_id": "87fea8df-3e0d-473a-a1bd-e6a76157f4ce",
      "name": "l2conn",
      "project_id": "dd9e484e058b48e18b820948dcbd480e",
      "remote_infos": [
        {
          "segmentation_id": 7127,
          "tunnel_ip": "192.168.111.111",
          "tunnel_port": 4789,
          "tunnel_type": "vxlan"
        }
      ],
      "status": "disconnect",
      "updated_at": "2025-07-28T08:23:09Z",
      "virsubnet_id": "2c649856-0d44-400c-8194-f6d67603e0eb",
      "vpc_id": "6ae030de-f630-476e-8284-7bcfbd94929d"
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "b6eb65d0-0079-4432-86b9-60a066fe21d4"
  },
  "request_id": "e08970b5f462162c4c7553fe3a6832fc"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
