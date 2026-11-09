# DeleteSqlFilterRule

This API is used to delete concurrency control rules of SQL statements.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/sql-filter/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --sql_filter_rules.[N].node_id
    required    string    body    Node ID.
  --sql_filter_rules.[N].rules.[N].patterns.[N]
    required    array<string>    body    A concurrency control rule of SQL statements.
  --sql_filter_rules.[N].rules.[N].sql_type
    required    string    body    SQL statement type.
    
    Values:
    **SELECT**,
    **UPDATE**,
    and **DELETE**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB DeleteSqlFilterRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB DeleteSqlFilterRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "sql_filter_rules": [
      {
        "node_id": "c01a5645eb2c4fb6a9373542f5366e50no07",
        "rules": [
          {
            "patterns": [
              {}
            ],
            "sql_type": "SELECT"
          }
        ]
      }
    ]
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
hcloud GaussDB DeleteSqlFilterRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for deleting concurrency control rules of SQL statements.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "aef6a470-fb63-4d5b-b644-12ead7e019b3"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
