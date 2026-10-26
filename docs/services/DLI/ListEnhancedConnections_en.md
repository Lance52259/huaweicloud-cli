# ListEnhancedConnections

This API is used to query the list of created enhanced datasource connections.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v2.0/{{project_id}}/datasource/enhanced-connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    The maximum number of connections to be queried. The default value is 100.
  --name
    optional    string    query    Connection name.
  --offset
    optional    integer    query    Query offset. The default value is 0. Note that the connections are sorted by creation time.
  --status
    optional    string    query    Connection status. The options are as follows:  ACTIVE: activated  DELETED: deleted
  --tags
    optional    string    query    Tag.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ListEnhancedConnections --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListEnhancedConnections --skeleton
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
    "name": "value",
    "offset": 1,
    "status": "value",
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ListEnhancedConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  connections
    array    Information about datasource connections.
  connections.available_queue_info
    array    Information about the VPC peering connection created for each queue.
  connections.available_queue_info.err_msg
    string    Detailed error message when the status is FAILED.
  connections.available_queue_info.name
    string    Queue name.
  connections.available_queue_info.peer_id
    string    ID of the VPC peering connection.
  connections.available_queue_info.status
    string    Connection status. CREATING: The datasource connection is being created. ACTIVE: The datasource connection is successfully created and properly connected to the destination address. FAILED: The datasource connection fails to be created.
  connections.available_queue_info.update_time
    integer    Update time.
  connections.create_time
    integer    Time when a connection is created. The time is converted to a UTC timestamp.
  connections.dest_network_id
    string    Subnet ID of the connected service.
  connections.dest_vpc_id
    string    The VPC ID of the connected service.
  connections.elastic_resource_pools
    array    Information about the VPC peering connection created for each elastic_resource_pool.
  connections.elastic_resource_pools.err_msg
    string    Detailed error message when the status is FAILED.
  connections.elastic_resource_pools.name
    string    Queue name.
  connections.elastic_resource_pools.peer_id
    string    ID of the VPC peering connection.
  connections.elastic_resource_pools.status
    string    Connection status. CREATING: The datasource connection is being created. ACTIVE: The datasource connection is successfully created and properly connected to the destination address. FAILED: The datasource connection fails to be created.
  connections.elastic_resource_pools.update_time
    integer    Update time.
  connections.hosts
    array    User-defined host information.
  connections.hosts.ip
    string    IPv4 address of the host.
  connections.hosts.name
    string    User-defined host name. The value can consist of 128 characters, including digits, letters, underscores (_), hyphens (-), and periods (.). It must start with a letter.
  connections.id
    string    Connection ID, which is the UUID of a datasource connection.
  connections.ipv6_enable
    boolean    enable IPv6。
  connections.isPrivis
    boolean    If project permission has been assigned to the enhanced datasource connection, the value of this field is false. Otherwise, the value is true.
  connections.name
    string    User-defined connection name.
  connections.status
    string    Connection status. The options are as follows: 
     ACTIVE: activated 
     DELETED: deleted
  count
    integer    Number of returned datasource connections.
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connections": [
    {
      "available_queue_info": [
        {
          "err_msg": "msg",
          "name": "resource_mode_1",
          "peer_id": "d2ae6628-fa37-4e04-806d-c59c497492d1",
          "status": "ACTIVE",
          "update_time": 1566889577861
        }
      ],
      "create_time": 1566888011125,
      "dest_network_id": "78f2562a-36e4-4b39-95b9-f5aab22e1281",
      "dest_vpc_id": "22094d8f-c310-4621-913d-4c4d655d8495",
      "elastic_resource_pools": [
        {
          "err_msg": "msg",
          "name": "resource_mode_1",
          "peer_id": "d2ae6628-fa37-4e04-806d-c59c497492d1",
          "status": "ACTIVE",
          "update_time": 1566889577861
        }
      ],
      "hosts": [
        {
          "ip": "192.168.0.2",
          "name": "ecs-97f8-0001"
        }
      ],
      "id": "4c693ecc-bab8-4113-a838-129cedc9a563",
      "ipv6_enable": true,
      "isPrivis": true,
      "name": "withvpc",
      "status": "ACTIVE"
    }
  ],
  "count": 1,
  "is_success": true,
  "message": "message"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
