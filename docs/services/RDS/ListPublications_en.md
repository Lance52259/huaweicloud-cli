# ListPublications

This API is used to query publications of a DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/replication/publications`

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
  --limit
    optional    integer    query    Number of records returned by a query.
  --offset
    optional    integer    query    Index offset. The query starts from the next piece of data indexed by this parameter. The value must be a non-negative number.
  --publication_db_name
    optional    string    query    Publication database name (fuzzy match).
  --publication_name
    optional    string    query    Publication name (fuzzy match).
  --subscriber_instance_id
    optional    string    query    Subscriber instance ID.
```

## Examples

1. Run `hcloud RDS ListPublications --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListPublications --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "publication_db_name": "value",
    "publication_name": "value",
    "subscriber_instance_id": "value"
  }
}
```

```bash
hcloud RDS ListPublications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "publications": [
    {
      "id": "da4a33c7-7b36-4a7f-95df-92d72c5669a7",
      "job_schedule": {
        "daily_frequency": {
          "active_start_time": "02:00:00",
          "freq_subday_type": "once"
        },
        "duration": {
          "active_end_date": "2099-12-31",
          "active_start_date": "1970-01-02"
        },
        "frequency": {
          "freq_interval": 1,
          "freq_type": "daily"
        },
        "id": "fdd139de-221d-4d18-909f-130e77b5b906"
      },
      "publication_database": "test_db",
      "publication_name": "pub_dbtest0103a",
      "status": "normal",
      "subscription_count": 0,
      "tables": [
        {
          "columns": [
            "id",
            "column1",
            "column2",
            "column3"
          ],
          "filter": {
            "filters": [
              {
                "column": "id",
                "condition": "\u003e",
                "value": "1"
              },
              {
                "column1": "id",
                "condition": "=",
                "value": "test0103a010"
              }
            ],
            "relation": "AND"
          },
          "filter_statement": "WHERE id \u003e '1' AND column1 = 'test0103a010'",
          "schema": "dbo",
          "table_name": "test0103a"
        }
      ]
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
