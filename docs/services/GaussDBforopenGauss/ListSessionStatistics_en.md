# ListSessionStatistics

This API is used to query the real-time session statistics of a database instance node.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/session-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --dimension
    required    string    query    **Definition**
     Real-time session statistics dimension.
    **Constraints**:
    N/A
    **Range**
    - usename：username.
    - client_addr：access source.
    - datname：database name.
    
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records returned by a query. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints**:
    N/A
    **Range**
    [1,100]
    **Default Value**
    100
  --offset
    optional    integer    query    **Definition**
    Index offset. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 0 and limit is set to 10, only the 1st to 10th records are displayed.
    **Constraints**:
    N/A
    **Range**
    [0, 2^31-1]
    **Default Value**
    0: The query starts from the first data record.
  --order
    optional    string    query    **Definition**
    Sorting mode of real-time session statistics.
    **Constraints**:
    N/A
    **Range**
    - ASC：ascending order based on the value of order_field.
    - DESC：descending order based on the value of order_field.
    
    **Default Value**
    ASC
  --order_field
    optional    string    query    **Definition**
    Field for sorting real-time session statistics.
    **Constraints**:
    N/A
    **Range**
    - active_num：number of active sessions.
    - total_num：total number of sessions.
    
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss ListSessionStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListSessionStatistics --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "dimension": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_field": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListSessionStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**:
    Total number of statistics records.
    **Range**:
    N/A
  statistics_list.[N].name
    string    **Definition**:
    Name of the statistical data.
    **Range**:
    N/A
  statistics_list.[N].active_num
    string    **Definition**:
    Number of active sessions.
    **Range**:
    ≥ 0
  statistics_list.[N].total_num
    string    **Definition**:
    Total number of sessions.
    **Range**:
    ≥ 0
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "statistics_list": [
    {
      "active_num": "50",
      "name": "root",
      "total_num": "100"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
