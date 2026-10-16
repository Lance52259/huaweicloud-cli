# ListHistorySql

SQL statement for querying user history

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/lts/history-sql`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_group_id
    required    string    query    Log group ID.
  --log_stream_id
    required    string    query    Log stream ID.
```

## Examples

```bash
hcloud LTS ListHistorySql --cli-profile=profileName --project_id=value --log_group_id=value --log_stream_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "last_use_time": 1669689650936,
      "sql_statement": "SELECT *"
    },
    {
      "last_use_time": 1666775421613,
      "sql_statement": "select count(\"t\") as pv"
    },
    {
      "last_use_time": 1666661494805,
      "sql_statement": "SELECT count(\"time\")"
    },
    {
      "last_use_time": 1666598233252,
      "sql_statement": "SELECT count(\"t\")  as pv"
    },
    {
      "last_use_time": 1666598226763,
      "sql_statement": "SELECT count(\"t\") "
    },
    {
      "last_use_time": 1666598222298,
      "sql_statement": "SELECT count(\"t\") as pv"
    },
    {
      "last_use_time": 1666598221585,
      "sql_statement": "SELECT count(\"t\") as p"
    },
    {
      "last_use_time": 1666598220276,
      "sql_statement": "SELECT count(\"t\") as "
    },
    {
      "last_use_time": 1666598212453,
      "sql_statement": "SELECT count(\"t\")"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "message": {
    "code": "LTS.0603",
    "details": "group or stream not exist"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "message": {
    "code": "LTS.0203",
    "details": "Internal Server Error"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
