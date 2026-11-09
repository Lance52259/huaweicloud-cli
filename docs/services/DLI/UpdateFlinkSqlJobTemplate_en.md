# UpdateFlinkSqlJobTemplate

This API is used to update an existing Flink job template.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/streaming/job-templates/{{template_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    integer    path    -
  --desc
    optional    string    body    Template description. The value can contain 0 to 2048 characters.
  --name
    optional    string    body    Module name. The value can contain 0 to 57 characters.
  --sql_body
    optional    string    body    Stream SQL statement, which contains at least three parts: source, query, and sink. The value can contain [0, 1024 x 1024] characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI UpdateFlinkSqlJobTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI UpdateFlinkSqlJobTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "desc": "Example template description.",
    "name": "simple_stream_sql",
    "sql_body": "select * from source_table"
  },
  "path": {
    "project_id": "value",
    "template_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI UpdateFlinkSqlJobTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "message": "Template updated."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.1205",
  "error_msg": "The template to be updated does not exist. Select an existing template."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
