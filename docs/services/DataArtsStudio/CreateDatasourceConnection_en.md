# CreateDatasourceConnection

This API is used to create a resource group network connection with other services.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/migration/instances/{{instance_id}}/connections`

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
  --dest_network_id
    required    string    body    Subnet network ID of the corresponding service, which is the subnet where the service requiring the connection is located.
  --dest_vpc_id
    required    string    body    VPC ID of the corresponding service.
  --name
    required    string    body    Connection name. The length is 64 characters. It consists of digits, letters, and underscores (_).
  --clusters.[N]
    optional    array<string>    body    List of cluster IDs to be connected. The maximum length of a single item is 128 characters.
  --hosts.[N].ip
    optional    string    body    IPv4 address of the host.
  --hosts.[N].name
    optional    string    body    Custom host name. The length is 128 characters. It consists of digits, letters, underscores (_), hyphens (-), and periods (.), and must start with a letter.
  --routetable_id
    optional    string    body    Route table associated with the subnet of the corresponding service.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateDatasourceConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateDatasourceConnection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "clusters": [
      {}
    ],
    "dest_network_id": "78f2562a-36e4-4b39-95b9-f5aab22e1281",
    "dest_vpc_id": "22094d8f-c310-4621-913d-4c4d655d8495",
    "hosts": [
      {
        "ip": "192.168.0.2",
        "name": "ecs-97f8-0001"
      }
    ],
    "name": "test",
    "routetable_id": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio CreateDatasourceConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  is_success
    boolean    Whether the request is executed successfully. The value **true** indicates that the request is executed successfully.
  message
    string    System prompt. This parameter may be empty when the request is executed successfully.
  connection_id
    string    Connection ID, which is used to identify the UUID of the resource group network connection.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "connection_id": "2a620c33-5609-40c9-affd-2b6453071b0f",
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
