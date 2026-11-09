# CreateDbsConnection

DBS connection

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/dbs-connection`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_type
    required    string    body    Database engine type
  --instance_id
    required    string    body    Instance ID, unique identifier of the instance
  --is_save_password
    required    boolean    body    Whether to save password
  --network_type
    required    string    body    Database source type
  --password
    required    string    body    Password
  --username
    required    string    body    Username
  --database_name
    optional    string    body    Database name
  --node_ids.[N]
    optional    array<string>    body    Node ID list
  --port
    optional    integer    body    Port, value range [1,65536]
  --remarks
    optional    string    body    Remarks
  --sql_record_flag
    optional    boolean    body    SQL record flag
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS CreateDbsConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateDbsConnection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database_name": "test_db",
    "engine_type": "mysql",
    "instance_id": "12345",
    "is_save_password": true,
    "network_type": "rds",
    "node_ids": [
      {}
    ],
    "password": "Passw0rd",
    "port": 3306,
    "remarks": "test connection",
    "sql_record_flag": true,
    "username": "root"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS CreateDbsConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  connection_id
    string    Connection ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
