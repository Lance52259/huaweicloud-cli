# AddSqlLimitingRecordNew

Add sql limiting record

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/sql-limiting/add-sql-limiting-record`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --engine_type
    required    string    body    Engine type
  --key_str
    required    string    body    sql limit sql keywords rules
  --max_connection
    required    integer    body    Max connections count
  --type
    required    string    body    SQL type
  --automaticity
    optional    boolean    body    Whether it is automated
  --duration
    optional    integer    body    duration time
  --his_sql_limiting_switch
    optional    boolean    body    Historical session rate limiting switch
  --max_waiting
    optional    integer    body    Max waiting time
  --node_ids.[N]
    optional    array<string>    body    Node id list
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS AddSqlLimitingRecordNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS AddSqlLimitingRecordNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "automaticity": false,
    "duration": -1,
    "engine_type": "MySQL",
    "his_sql_limiting_switch": false,
    "key_str": "select~from~abc",
    "max_connection": 1,
    "max_waiting": -1,
    "node_ids": [
      {}
    ],
    "type": "SELECT"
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
hcloud DAS AddSqlLimitingRecordNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    boolean    status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
