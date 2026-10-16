# ShowLogBackup

This API is used to query log information.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/logs/search`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to query.
  --instance_name
    required    string    body    Node name. Obtain the **name** attribute in instances by referring to [Querying Cluster Details](ShowClusterDetail.xml).
  --log_type
    required    string    body    Log type. The types of logs that can be queried are **deprecation**, **indexingSlow**, **searchSlow**, and **instance**.
  --keyword
    optional    string    body    Based on the keyword that needs to be filtered according to the log content field value, note that the searched logs contain the keyword.
  --level
    optional    string    body    Log level. The levels of logs that can be queried are **INFO**, **ERROR**, **DEBUG**, and **WARN**.
  --limit
    optional    integer    body    Specify the number of log entries to return; the default is 100 entries, with a maximum of 10,000 entries, and the total log size should not exceed 1MB.
  --time_index
    optional    string    body    Return logs before the specified time.
```

## Examples

1. Run `hcloud CSS ShowLogBackup/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS ShowLogBackup/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_name": "value",
    "keyword": "value",
    "level": "value",
    "limit": 1,
    "log_type": "value",
    "time_index": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS ShowLogBackup/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  logList.[N].content
    string    Log content.
  logList.[N].date
    string    Date.
  logList.[N].level
    string    Log level.
  type
    string    Query the type of log.
  completed
    boolean    **Parameter Explanation**：
    Check whether the log file has been queried.
    **Range of values**：
    - true: The log file has been queried and no more results are available.
    - false: The query result is returned in advance because the number of logs reaches the requested number or the log size reaches 1 MB.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "logList": [
    {
      "content": "xxxxxx",
      "date": "2021-10-08T03:55:54,718",
      "level": "INFO"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
