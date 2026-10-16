# CreateEnhancedConnection

This API is used to create an enhanced datasource connection with other services.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v2.0/{{project_id}}/datasource/enhanced-connections`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dest_network_id
    required    string    body    The subnet ID of the to-be-connected service.
  --dest_vpc_id
    required    string    body    The ID of the service VPC to be connected.
  --name
    required    string    body    Name of a connection. The value consists of 64 characters, including digits, letters, and underscores (_).
  --elastic_resource_pools.[N]
    optional    array<string>    body    List of elastic resource pool names that are available for datasource connections.
  --hosts.[N].ip
    optional    string    body    IPv4 address of the host.
  --hosts.[N].name
    optional    string    body    User-defined host name. The value can consist of 128 characters, including digits, letters, underscores (_), hyphens (-), and periods (.). It must start with a letter.
  --queues.[N]
    optional    array<string>    body    List of queue names that are available for datasource connections.
  --routetable_id
    optional    string    body    ID of the route table associated with the subnet of the service you want to connect to.
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].value
    optional    string    body    Value
```

## Examples

1. Run `hcloud DLI CreateEnhancedConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateEnhancedConnection --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "dest_network_id": "value",
    "dest_vpc_id": "value",
    "elastic_resource_pools": [
      {}
    ],
    "hosts": [
      {
        "ip": "value",
        "name": "value"
      }
    ],
    "name": "value",
    "queues": [
      {}
    ],
    "routetable_id": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI CreateEnhancedConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  connection_id
    string    Connection ID, which is the UUID of a datasource connection.
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "connection_id": "2a620c33-5609-40c9-affd-2b6453071b0f",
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
