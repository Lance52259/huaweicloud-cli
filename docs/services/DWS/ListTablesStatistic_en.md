# ListTablesStatistic

Querying Table Skew or Dirty Page Rate Information.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/dms/tables/statistic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --limit
    required    integer    query    Number of records displayed per page.
  --offset
    required    integer    query    Offset from which the query starts, which is greater or equal to 0.
  --rate_type
    required    string    query    Type of information to be queried. This parameter is set to a fixed value.
    skew:table skew rate.
    dirtyPage:dirty page rate.
  --filter
    optional    string    query    Query condition. This parameter is set to a fixed value.
    db_name:database name.
    schema_name:schema name.
    table_name:table name.
    table_owner:table owner.
  --order_by
    optional    string    query    Sorting field This parameter is set to a fixed value.
    table_size:table size.
    rate:table skew rate or dirty page rate.
  --sort_by
    optional    string    query    Ascending or descending. This parameter is set to a fixed value.
    ASC:ascending
    DESC:descending
  --value
    optional    string    query    Value of a query condition.
```

## Examples

1. Run `hcloud DWS ListTablesStatistic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ListTablesStatistic --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "filter": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "rate_type": "value",
    "sort_by": "value",
    "value": "value"
  }
}
```

```bash
hcloud DWS ListTablesStatistic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  collect_time
    integer    Millisecond-level timestamp of the data collection time
  data.[N].db_name
    string    Database name
  data.[N].schema_name
    string    Schema name
  data.[N].table_name
    string    Table name
  data.[N].table_owner
    string    Table owner
  data.[N].table_size
    string    Table size
  data.[N].skew_rate
    number    Skew rate
  data.[N].dirty_page_rate
    number    Dirty page rate
  count
    integer    Total list size
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "collect_time": 0,
  "count": 1,
  "data": [
    {
      "db_name": "postgres",
      "dirty_page_rate": 0.77,
      "schema_name": "pmk",
      "skew_rate": null,
      "table_name": "pmk_snapshot_coordinator_stat",
      "table_owner": "Ruby",
      "table_size": "224 KB"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
