# CreateDatasourceConnection

This API is used to create a resource group network connection with other services.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/migration/instances/{{instance_id}}/connections`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DataArtsStudio CreateDatasourceConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateDatasourceConnection --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "clusters": [
      {}
    ],
    "dest_network_id": "value",
    "dest_vpc_id": "value",
    "hosts": [
      {
        "ip": "value",
        "name": "value"
      }
    ],
    "name": "value",
    "routetable_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateDatasourceConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
