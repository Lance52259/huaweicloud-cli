# ListSessionTopSqlStatistics

This API is used to query top SQL statistics of real-time sessions.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/session/statistic/top-sql`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --limit
    required    integer    query    **Definition** :
    Number of records returned by a query. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints** :
    N/A
    **Range** :
    [1, 100]
    **Default Value** :
    100
  --offset
    required    integer    query    **Definition** :
    Index offset. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 0 and limit is set to 10, only the 1st to 10th records are displayed.
    **Constraints** :
    N/A
    **Range** :
    N/A
    **Default Value** :
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListSessionTopSqlStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListSessionTopSqlStatistics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListSessionTopSqlStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**:
    Total number of statistics records.
    **Range**:
    N/A
  top_sql_info.[N].node_name
    string    **Definition**:
    Node name.
    **Range**:
    N/A
  top_sql_info.[N].unique_sql_id
    string    **Definition**:
    Normalized SQL ID.
    **Range**:
    N/A
  top_sql_info.[N].query
    string    **Definition**:
    Query statement.
    **Range**:
    N/A
  top_sql_info.[N].count
    integer    **Definition**:
    Number of executed SQL statements.
    **Range**:
    ≥ 0
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "top_sql_info": [
    {
      "count": 125,
      "node_name": "cn_5001",
      "query": "select pg_sleep(50)",
      "unique_sql_id": "3545025713"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
