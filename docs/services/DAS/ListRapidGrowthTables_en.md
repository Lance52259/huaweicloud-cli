# ListRapidGrowthTables

get rapidly growing tables

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/space/get-rapid-growth-tables`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --engine_type
    required    string    query    database engine type
  --database_name
    optional    string    query    Database name
  --keyword
    optional    string    query    keyword
```

## Examples

1. Run `hcloud DAS ListRapidGrowthTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListRapidGrowthTables --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "engine_type": "value",
    "keyword": "value"
  }
}
```

```bash
hcloud DAS ListRapidGrowthTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tables.[N].db_name
    string    database name
  tables.[N].table_name
    string    Table name
  tables.[N].growth
    number    growth amount, unit MB
  threshold
    integer    diagnosis threshold
  last_diagnose_timestamp
    integer    last diagnosis time
  first2_last_timestamp
    integer    last diagnosis time
  second2_last_timestamp
    integer    second last diagnosis time
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
