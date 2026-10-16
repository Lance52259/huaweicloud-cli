# ShowDasRecommendSqlLimitRule

Automatically recommends SQL throttling rules based on conditions (including average execution time, count, maximum execution time, or a combination of the three criteria)

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/das-recommend-sql-limit-rule`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --instance_id
    required    string    path    Instance ID
  --engine_type
    required    string    body    Engine type, currently only supports mysql or taurus
  --recommend_count
    required    integer    body    Recommended count
  --node_id
    optional    string    body    If Taurus is selected, node ID must be specified
  --rds_recommendation_type
    optional    string    body    For RDS type, options include 'count', 'average_time', 'max_time', or 'all'
  --taurus_recommendation_type
    optional    string    body    For Taurus type, options include 'count' or 'avg_time'
```

## Examples

1. Run `hcloud DAS ShowDasRecommendSqlLimitRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowDasRecommendSqlLimitRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "engine_type": "value",
    "node_id": "value",
    "rds_recommendation_type": "value",
    "recommend_count": 1,
    "taurus_recommendation_type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ShowDasRecommendSqlLimitRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    Instance ID
  sql_limit_infos.[N].raw_sql.session_id
    number    Session ID
  sql_limit_infos.[N].raw_sql.host
    string    Host IP
  sql_limit_infos.[N].raw_sql.sql
    string    SQL statement
  sql_limit_infos.[N].raw_sql.db
    string    Database name
  sql_limit_infos.[N].raw_sql.user
    string    Session user
  sql_limit_infos.[N].raw_sql.sql_type
    string    SQL type
  sql_limit_infos.[N].raw_sql.time
    integer    Time
  sql_limit_infos.[N].average_time
    number    Average time
  sql_limit_infos.[N].keyword
    string    keyword
  sql_limit_infos.[N].recommend_type
    string    Recommend type
  sql_limit_infos.[N].count
    number    Count
  sql_limit_infos.[N].max_time
    integer    Provided by MySQL, not available in Taurus
  sql_limit_infos.[N].exe_time
    integer    Execution time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "string",
  "sql_limit_infos": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
