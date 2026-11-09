# ExecuteTuning

Execute tuning

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/tuning/exe-tuning`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --database_name
    required    string    body    Database name
  --sql_script
    required    string    body    SQL statement for diagnosis
  --node_id
    optional    string    body    Execution Node ID, unique identifier of the instance node
  --node_type
    optional    string    body    Execution Node type
  --schema_name
    optional    string    body    schema name
  --use_default_search_path
    optional    boolean    body    Whether to use search_path as environment variable, available when diagnosing Instance type as postgresql
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ExecuteTuning --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ExecuteTuning --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database_name": "test_db",
    "node_id": "node-123",
    "node_type": "master",
    "schema_name": "public",
    "sql_script": "SELECT * FROM users",
    "use_default_search_path": true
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
hcloud DAS ExecuteTuning --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  message_id.[N]
    array<string>    List of message id
  status
    boolean    status
  quota_exceeded
    boolean    Whether the creation limit of the diagnostic task has been exceeded
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
