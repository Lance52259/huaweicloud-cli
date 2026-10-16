# ShowEnhancedConnection

This API is used to query the created enhanced datasource connections.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v2.0/{{project_id}}/datasource/enhanced-connections/{{connection_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID, which is the UUID of a datasource connection.
```

## Examples

```bash
hcloud DLI ShowEnhancedConnection --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  available_queue_info
    array    Information about the VPC peering connection created for each queue.
  available_queue_info.err_msg
    string    Detailed error message when the status is FAILED.
  available_queue_info.name
    string    Queue name.
  available_queue_info.peer_id
    string    ID of the VPC peering connection.
  available_queue_info.status
    string    Connection status. CREATING: The datasource connection is being created. ACTIVE: The datasource connection is successfully created and properly connected to the destination address. FAILED: The datasource connection fails to be created.
  available_queue_info.update_time
    integer    Update time.
  create_time
    integer    Time when a connection is created. The time is converted to a UTC timestamp.
  dest_network_id
    string    Subnet ID of the connected service.
  dest_vpc_id
    string    The VPC ID of the connected service.
  elastic_resource_pools
    array    Information about the VPC peering connection created for each elastic_resource_pool.
  elastic_resource_pools.err_msg
    string    Detailed error message when the status is FAILED.
  elastic_resource_pools.name
    string    Queue name.
  elastic_resource_pools.peer_id
    string    ID of the VPC peering connection.
  elastic_resource_pools.status
    string    Connection status. CREATING: The datasource connection is being created. ACTIVE: The datasource connection is successfully created and properly connected to the destination address. FAILED: The datasource connection fails to be created.
  elastic_resource_pools.update_time
    integer    Update time.
  hosts
    array    User-defined host information.
  hosts.ip
    string    IPv4 address of the host.
  hosts.name
    string    User-defined host name. The value can consist of 128 characters, including digits, letters, underscores (_), hyphens (-), and periods (.). It must start with a letter.
  id
    string    Connection ID, which is the UUID of a datasource connection.
  ipv6_enable
    boolean    enable IPv6
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is executed.
  message
    string    System prompt. If execution succeeds, the message is left blank.
  name
    string    User-defined connection name.
  status
    string    Connection status. The options are as follows: 
     ACTIVE: activated 
     DELETED: deleted
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
  "is_success": true,
  "message": "message",
  "name": "withvpc",
  "status": "ACTIVE"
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
