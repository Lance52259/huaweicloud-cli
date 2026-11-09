# CreateTuning

Executing a SQL diagnosis.
This API is used to perform a SQL diagnosis.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/tuning/create-tuning`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --connection_id
    required    string    path    Connection ID
  --database_name
    required    string    body    Database name
  --sql_script
    required    string    body    SQL script
  --node_id
    optional    string    body    Node ID
  --node_type
    optional    string    body    Node type
  --schema_name
    optional    string    body    Schema name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS CreateTuning --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateTuning --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database_name": "string",
    "node_id": "string",
    "node_type": "string",
    "schema_name": "string",
    "sql_script": "string"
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
hcloud DAS CreateTuning --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  message_id.[N]
    array<string>    Diagnosis information ID
  status
    boolean    Status
  quota_exceeded
    boolean    Diagnosing the quota status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message_id": [
    "string"
  ],
  "quota_exceeded": true,
  "status": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
