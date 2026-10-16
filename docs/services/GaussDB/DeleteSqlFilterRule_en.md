# DeleteSqlFilterRule

This API is used to delete concurrency control rules of SQL statements.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/sql-filter/rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud GaussDB DeleteSqlFilterRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB DeleteSqlFilterRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "sql_filter_rules": [
      {
        "node_id": "value",
        "rules": [
          {
            "patterns": [
              {}
            ],
            "sql_type": "value"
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

```bash
hcloud GaussDB DeleteSqlFilterRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
