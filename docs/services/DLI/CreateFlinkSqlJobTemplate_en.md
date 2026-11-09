# CreateFlinkSqlJobTemplate

This API is used to create a Flink job template. A maximum of 100 Flink job templates can be created.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/streaming/job-templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    Module name. The value can contain 0 to 57 characters.
  --desc
    optional    string    body    Template description. The value can contain 0 to 2048 characters.
  --job_type
    optional    string    body    Job template type. The default value is **flink_sql_job**. Only **flink_sql_job** and **flink_opensource_sql_job** are supported.
  --sql_body
    optional    string    body    Stream SQL statement, which contains at least three parts: source, query, and sink. The value can contain 0 to 2048 characters.
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].value
    optional    string    body    Value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI CreateFlinkSqlJobTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateFlinkSqlJobTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "desc": "Template description.",
    "job_type": "flink_sql_job",
    "name": "simple_stream_sql",
    "sql_body": "select * from source_table",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI CreateFlinkSqlJobTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is successful.
  message
    string    Message content.
  template.create_time
    integer    Time when the template was created.
  template.desc
    string    Template description.
  template.job_type
    string    Template type.
  template.name
    string    Template name.
  template.template_id
    integer    Template ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "Created.",
  "template": {
    "create_time": 1516952710040,
    "desc": "Quick Start Example",
    "job_type": "flink_sql_job",
    "name": "IoT_example",
    "template_id": 0
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.18006",
  "error_msg": "The template name cannot be left empty. Specify a template non-empty name."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
