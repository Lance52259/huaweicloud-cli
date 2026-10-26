# ListOnlineDdlTaskRecords

This API is used to query lock-free change task records.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/operation-records`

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
    
    - **en-us**: English
    - **zh-cn**: Chinese
    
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
    optional    string    query    **Definition**
    
    End timestamp of the query. The value is a UNIX timestamp, in milliseconds. The time zone is the standard UTC time zone.
    When specifying the parameter, convert the local time from your relevant time zone to a UTC timestamp first. For example, for a time in the Beijing time zone (UTC+08:00), subtract 8 hours to get the UTC timestamp.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 13 characters. Only digits are allowed.
    
    **Default Value**
    
    N/A
  --limit
    optional    integer    query    **Definition**
    
    Number of records returned by a query.
    
    **Constraints**
    
    The value must be a non-negative integer.
    
    **Range**
    
    1–100
    
    **Default Value**
    
    10
  --offset
    optional    integer    query    **Definition**
    
    Index offset. The query starts from the next piece of data indexed by this parameter.
    
    **Constraints**
    
    The value must be a non-negative integer.
    
    **Range**
    
    ≥ 0
    
    **Default Value**
    
    0
  --start_time
    optional    string    query    **Definition**
    
    Start timestamp of the query. The value is a UNIX timestamp, in milliseconds. The time zone is the standard UTC time zone.
    When specifying the parameter, convert the local time from your relevant time zone to a UTC timestamp first. For example, for a time in the Beijing time zone (UTC+08:00), subtract 8 hours to get the UTC timestamp.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 13 characters. Only digits are allowed.
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListOnlineDdlTaskRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListOnlineDdlTaskRecords --skeleton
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
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListOnlineDdlTaskRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  records.[N].task_id
    string    **Definition**
    
    ID of a lock-free change task record.
    
    **Range**
    
    N/A
  records.[N].task_content.[N].schema
    string    **Definition**
    
    Target database of a lock-free change.
    
    **Range**
    N/A
  records.[N].task_content.[N].ddl_info.[N].table
    string    **Definition**
    
    Target table for a lock-free change.
    
    **Range**
    N/A
  records.[N].task_content.[N].ddl_info.[N].sql
    string    **Definition**
    
    SQL statement for a lock-free change.
    
    **Range**
    N/A
  records.[N].created_at
    integer    **Definition**
    
    Time when a lock-free change task was created. The value is a 13-digit timestamp in milliseconds.
    
    **Range**
    N/A
  records.[N].ended_at
    integer    **Definition**
    
    End time of a lock-free change task. The value is a 13-digit timestamp in milliseconds.
    
    **Range**
    N/A
  records.[N].task_status
    string    **Definition**
    
    Execution status of a lock-free change task.
    
    **Range**
    - **checking**: The pre-check is being performed.
    - **check successful**: The pre-check is successful.
    - **check failed**: The pre-check failed.
    - **altering**: The change step is being performed.
    - **alter successful**: The change step is successful.
    - **alter failed**: The change step failed.
    - **stopping**: The task is being stopped.
    - **stop successful**: The stop step is successful.
    - **stop failed**: The stop step failed.
    - **cleaning**: The step of cleaning up temporary tables is being executed.
    - **clean successful**: The step of cleaning up temporary tables is successful.
    - **clean failed**: The step of cleaning up temporary tables failed.
  records.[N].alter_stage
    integer    **Definition**
    
    Running phase of a lock-free change task at the database kernel layer.
    
    **Range**
    
    - **0**: The lock-free change task has not started.
    - **1**: Resources have been initialized for the lock-free change task.
    - **2**: The lock-free change task is running.
    - **3**: The lock-free change task is complete.
  records.[N].percentage
    number    **Definition**
    
    Progress of a lock-free change task. The value is accurate to one decimal place.
    
    **Range**
    
    0.0–100.0
  records.[N].error_reason
    string    **Definition**
    
    Cause of the failure of a lock-free change task. A value is returned when the task fails to be executed.
    
    **Range**
    N/A
  records.[N].temp_table_name
    string    **Definition**
    
    Name of a temporary table involved in a lock-free change task. A value is returned when automatic temporary table cleanup is disabled.
    
    **Range**
    N/A
  total_count
    integer    **Definition**
    Total number of lock-free change task records. The value is an integer.
    
    **Range**
    ≥ 0
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "alter_stage": 3,
      "created_at": 1743563656172,
      "ended_at": 1743563683552,
      "error_reason": "XXX",
      "percentage": 100,
      "task_content": [
        {
          "ddl_info": [
            {
              "sql": "Alter table test_tb add name varchar(11)",
              "table": "test_tb"
            }
          ],
          "schema": "testdb"
        }
      ],
      "task_id": "42371a73-a6ec-43e4-89d6-540f492f7e7b",
      "task_status": "alter successful",
      "temp_table_name": "~test_tb_20250402111436_del"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
