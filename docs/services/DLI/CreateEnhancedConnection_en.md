# CreateEnhancedConnection

This API is used to create an enhanced datasource connection with other services.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v2.0/{{project_id}}/datasource/enhanced-connections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI CreateEnhancedConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateEnhancedConnection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dest_network_id": "78f2562a-36e4-4b39-95b9-f5aab22e1281",
    "dest_vpc_id": "22094d8f-c310-4621-913d-4c4d655d8495",
    "elastic_resource_pools": [
      {}
    ],
    "hosts": [
      {
        "ip": "192.168.0.2",
        "name": "ecs-97f8-0001"
      }
    ],
    "name": "test",
    "queues": [
      {}
    ],
    "routetable_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI CreateEnhancedConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
