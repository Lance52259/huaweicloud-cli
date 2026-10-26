# ListDatasourceConnections

This API is used to query the list of DLI resource group network connections created by the user.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/migration/instances/{{instance_id}}/connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --instance_id
    required    string    path    DataArts Studio InstanceId.
  --limit
    optional    integer    query    Maximum number of connections to query. The default value is **100**.
  --name
    optional    string    query    Connection name, used for exact match.
  --offset
    optional    integer    query    Query result offset. The default value is **0** (connections are sorted by creation time).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListDatasourceConnections --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListDatasourceConnections --skeleton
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
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListDatasourceConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed successfully. The value **true** indicates that the request is executed successfully.
  message
    string    System prompt. This parameter may be empty when the request is executed successfully.
  connections.[N].id
    string    Connection ID, which is used to identify the UUID of the resource group network connection.
  connections.[N].name
    string    User-defined connection name when creating the connection.
  connections.[N].status
    string    Connection status. Options:
    **NORMAL**: Normal.
    **ABNORMAL**: Abnormal.
    **FAILED**: Failed.
  connections.[N].available_cluster_info.[N].peer_id
    string    VPC peering connection ID.
  connections.[N].available_cluster_info.[N].status
    string    Connection status. Options:
    **CREATING**: The resource group network connection is being created.
    **ACTIVE**: The resource group network connection has been created successfully and the connection to the destination address is normal.
    **FAILED**: The resource group network connection failed to be created.
  connections.[N].available_cluster_info.[N].name
    string    Cluster name.
  connections.[N].available_cluster_info.[N].err_msg
    string    Detailed error message when the status is failed.
  connections.[N].available_cluster_info.[N].update_time
    integer    Update time.
  connections.[N].dest_vpc_id
    string    VPC ID of the corresponding service.
  connections.[N].dest_network_id
    string    Subnet network ID of the corresponding service.
  connections.[N].create_time
    integer    Connection creation time. It is a UTC timestamp.
  connections.[N].hosts.[N].name
    string    Custom host name. The length is 128 characters. It consists of digits, letters, underscores (_), hyphens (-), and periods (.), and must start with a letter.
  connections.[N].hosts.[N].ip
    string    IPv4 address of the host.
  connections.[N].routes.[N].name
    string    Route name. The length ranges from 1 to 64 characters.
  connections.[N].routes.[N].cidr
    string    Route CIDR range.
  connections.[N].routes.[N].create_time
    integer    Route creation time.
  count
    integer    Number of returned resource group network connections.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connections": [
    {
      "available_cluster_info": [
        {
          "err_msg": "",
          "name": "resource_mode_1",
          "peer_id": "d2ae6628-fa37-4e04-806d-c59c497492d1",
          "status": "ACTIVE",
          "update_time": 1566889577861
        }
      ],
      "create_time": 1566888011125,
      "dest_network_id": "78f2562a-36e4-4b39-95b9-f5aab22e1281",
      "dest_vpc_id": "22094d8f-c310-4621-913d-4c4d655d8495",
      "hosts": [
        {
          "ip": "192.168.0.2",
          "name": "ecs-97f8-0001"
        }
      ],
      "id": "4c693ecc-bab8-4113-a838-129cedc9a563",
      "name": "withvpc",
      "routes": [
        {
          "cidr": "192.168.55.0/24",
          "create_time": 1516952710740,
          "name": "route-0001"
        }
      ],
      "status": "NORMAL"
    }
  ],
  "count": 1,
  "is_success": true,
  "message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DMR.00002",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
