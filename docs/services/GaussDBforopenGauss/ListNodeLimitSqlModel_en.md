# ListNodeLimitSqlModel

This API is used to query SQL templates of a specified node.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/list-node-limit-sql-model`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --node_id
    required    string    query    **Definition**:
    Node ID. To obtain the value, see [Querying the Components of a DB Instance](#EN-US_TOPIC_0000001977546474).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    1~100
    **Default Value**:
    10
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**:
    The value must be a non-negative integer.
    **Range**:
    0 ~10000
    **Default Value**:
    0: The query starts from the first data record.
  --sql_model
    optional    string    query    **Definition**:
    SQL template.
    **Constraints**:
    N/A
    **Range**:
    The value can contain only uppercase letters, lowercase letters, underscores (_), digits, spaces, and the following special characters $\?=+;()><,."
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListNodeLimitSqlModel --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListNodeLimitSqlModel --skeleton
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
    "node_id": "value",
    "offset": 1,
    "sql_model": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListNodeLimitSqlModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  node_limit_sql_model_list.[N].sql_id
    string    **Definition**:
    SQL ID of the throttling task.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  node_limit_sql_model_list.[N].sql_model
    string    **Definition**:
    SQL template of the throttling task.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  limit
    integer    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    0~100
    **Default Value**:
    N/A
  offset
    integer    **Definition**:
    Index offset.
    **Constraints**:
    N/A
    **Range**:
    0~10000
    **Default Value**:
    N/A
  total_count
    integer    **Definition**:
    Total number of SQL templates.
    **Constraints**:
    N/A
    **Range**:
    0~10000
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 10,
  "list": [
    {
      "sql_id": "59b6a1a278844ac48119d86512e0000",
      "sql_model": "select * from table where id= ?"
    }
  ],
  "offset": 1,
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
