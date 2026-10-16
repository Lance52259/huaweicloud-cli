# CreateDatasourceConnection

This API is used to create a basic datasource connection with other services. For details about how to use the console interface, see Basic Datasource Connections. Datasource connections cannot be created for the default queue.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v2.0/{{project_id}}/datasource-connection`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    Name of a connection.
  --network_id
    required    string    body    The subnet ID of the to-be-connected service.
  --security_group_id
    required    string    body    The ID of the security group, where the service with the connection to be created belongs.
  --service
    required    string    body    The name of the connected service. Currently, the value can be CloudTable.OpenTSDB, CloudTable, MRS.OpenTSDB, DWS, RDS, or CSS. 
     Note: 
     is case insensitive.
  --url
    required    string    body    URL used for accessing the service by external systems. The value can contain a maximum of 512 characters.
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].value
    optional    string    body    Value
```

## Examples

1. Run `hcloud DLI CreateDatasourceConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateDatasourceConnection --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "name": "value",
    "network_id": "value",
    "security_group_id": "value",
    "service": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI CreateDatasourceConnection --cli-profile=profileName --cli-jsonInput=request.json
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
  "connection_id": "string",
  "is_success": true,
  "message": "\"\""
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
