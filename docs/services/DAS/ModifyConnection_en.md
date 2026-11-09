# ModifyConnection

modify instance connection

- Service: DAS (DAS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/connections/{{connection_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --is_save_password
    required    boolean    body    whether to save password
  --password
    required    string    body    password
  --username
    required    string    body    username
  --database_name
    optional    string    body    Database name
  --node_ids.[N]
    optional    array<string>    body    node ID list
  --port
    optional    integer    body    port
  --remarks
    optional    string    body    remark
  --sql_record_flag
    optional    boolean    body    SQL record switch
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ModifyConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ModifyConnection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database_name": "test_db",
    "is_save_password": true,
    "node_ids": [
      {}
    ],
    "password": "newpassword",
    "port": 3306,
    "remarks": "updated connection",
    "sql_record_flag": true,
    "username": "root"
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ModifyConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
