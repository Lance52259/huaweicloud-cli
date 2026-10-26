# ListIntelligentKillSessionHistory

This API is used to query intelligently killed sessions.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/intelligent-kill-session/history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --end_time
    required    integer    query    **Definition**
    
    Timestamp when the query ends.
    
    **Constraints**
    
    The value of **end_time** must be later than that of **start_time**.
    
    **Range**
    
    The value is a Unix timestamp in milliseconds and represents UTC time. When specifying the parameter, convert the local time from your relevant time zone to a UTC timestamp first. For example, for a time in the Beijing time zone (UTC+08:00), subtract 8 hours to get the UTC timestamp.
    
    **Default Value**
    
    N/A
  --node_id
    required    string    query    **Definition**
    
    Node ID, which uniquely identifies a node.
    
    To obtain this value, see [Querying Details of a DB Instance](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlInstanceInfoUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **no07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --start_time
    required    integer    query    **Definition**
    
    Timestamp when the query starts.
    
    **Constraints**
    
    The value of **start_time** must be earlier than that of **end_time**.
    
    **Range**
    
    The value is a Unix timestamp in milliseconds and represents UTC time. When specifying the parameter, convert the local time from your relevant time zone to a UTC timestamp first. For example, for a time in the Beijing time zone (UTC+08:00), subtract 8 hours to get the UTC timestamp.
    
    **Default Value**
    
    N/A
  --limit
    optional    string    query    **Definition**
    
    Number of records returned by a query.
    
    **Constraints**
    
    The value must be a non-negative integer.
    
    **Range**
    
    1–100
    
    **Default Value**
    
    100
  --offset
    optional    string    query    **Definition**
    
    Index offset. The query starts from the next piece of data indexed by this parameter.
    
    **Constraints**
    
    The value must be a non-negative integer.
    
    **Range**
    
    ≥ 0
    
    **Default Value**
    
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListIntelligentKillSessionHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListIntelligentKillSessionHistory --skeleton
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
    "end_time": 1,
    "limit": "value",
    "node_id": "value",
    "offset": "value",
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListIntelligentKillSessionHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  intelligent_kill_session_histories.[N].task_id
    string    **Definition**
    
    ID of the intelligent session killing task.
    
    **Range**
    
    N/A
  intelligent_kill_session_histories.[N].start_time
    integer    **Definition**
    
    Start time of the intelligent session killing.
    
    **Range**
    
    Timestamp (in seconds) when the intelligent session killing starts.
  intelligent_kill_session_histories.[N].end_time
    integer    **Definition**
    
    End time of the intelligent session killing.
    
    **Range**
    
    Timestamp (in seconds) when the intelligent session killing ends.
  intelligent_kill_session_histories.[N].download_link
    string    **Definition**
    
    Download link of intelligently killed sessions.
    
    **Range**
    
    N/A
  total_count
    integer    **Definition**
    
    Total number of records.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "intelligent_kill_session_histories": [
    {
      "download_link": "https://download_link_1",
      "end_time": 1774873540,
      "start_time": 1774873540,
      "task_id": "1774873478588"
    },
    {
      "download_link": "https://download_link_2",
      "end_time": 1774873618,
      "start_time": 1774873618,
      "task_id": "1774873605464"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
