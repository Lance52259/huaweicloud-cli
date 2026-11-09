# CreateDatasourceConnection

This API is used to create a basic datasource connection with other services. For details about how to use the console interface, see Basic Datasource Connections. Datasource connections cannot be created for the default queue.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v2.0/{{project_id}}/datasource-connection`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI CreateDatasourceConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateDatasourceConnection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "name": "test1",
    "network_id": "e83ba67d-e812-42d3-908d-6ea0b2cc5ecb",
    "security_group_id": "a07ab107-a4ad-4835-ad09-08a2f2efccdb",
    "service": "ct",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "url": "cloudtable-8636-zk2-ldQklrNa.mycloudtable.com:2181,cloudtable-8636-zk3-N9EEH4mI.mycloudtable.com:2181,cloudtable-8636-zk1-78Lt0l8L.mycloudtable.com:2181"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI CreateDatasourceConnection --cli-profile=profileName --cli-jsonInput=request.json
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
