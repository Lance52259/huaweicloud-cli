# BatchSetSqlLimitingSwitch

Sql Limitbatch Set Switch New

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/sql-limiting/batch-set-switch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_type
    required    string    body    database engine type
  --instance_ids.[N]
    required    array<string>    body    instance ID list
  --switch_on
    required    boolean    body    switch status
  --switch_type
    required    string    body    set switch type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS BatchSetSqlLimitingSwitch --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS BatchSetSqlLimitingSwitch --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "engine_type": "mysql",
    "instance_ids": [
      {}
    ],
    "switch_on": true,
    "switch_type": "sqllimit"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS BatchSetSqlLimitingSwitch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
