# ShowAlarmHistoryRecord

This API is used to query alarms.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/alarm-history-record`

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
  --limit
    required    integer    query    **Definition**:
    Number of records returned by a query. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints**:
    N/A
    **Range**:
    [1, 50]
    **Default Value**:
    50
  --offset
    required    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 1 and limit is set to 10, only the 2nd to 11th records are displayed.
    **Constraints**:
    N/A
    **Range**:
    [0, 2^31-1]
    **Default Value**:
    0: The query starts from the first data record
  --start_time
    required    string    query    **Definition**:
    Query start time.
    **Constraints**:
    N/A
    **Range**:
    The value is in the yyyy-mm-ddThh:mm:ssZ format. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800. Up to seven days of data can be retrieved.
    **Default Value**:
    N/A
  --level
    optional    integer    query    **Definition**:
    Instance alarm severity.
    **Constraints**:
    N/A
    **Range**:
    - 1：critical
    - 2：major
    - 3：minor
    - 4：warning
    
    **Default Value**:
    1
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ShowAlarmHistoryRecord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ShowAlarmHistoryRecord --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "level": 1,
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ShowAlarmHistoryRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**：
    Total number.
    **Default Value**：
    N/A
  history_records.[N].alarm_id
    string    **Definition**：
    Alarm rule ID.
    **Range**：
    N/A
  history_records.[N].name
    string    **Definition**：
    Alarm rule name.
    **Range**：
    N/A
  history_records.[N].status
    string    **Definition**：
    Alarm status.
    **Range**：
    - ok：The alarm is cleared.
    - alarm：The alarm is active.
    - invalid：The alarm is invalid.
  history_records.[N].alarm_type
    string    **Definition**：
    Alarm rule type.
    **Range**：
    - EVENT.SYS：system event alarm.
    - EVENT.CUSTOM：custom event alarm.
    - DNSHealthCheck：DNS health check alarm.
    - RESOURCE_GROUP：resource group alarm.
    - MULTI_INSTANCE：alarm for a specific resource.
  history_records.[N].level
    integer    **Definition**：
    Historical alarm severity.
    **Range**：
    - 1：critical.
    - 2：major.
    - 3：minor.
    - 4：warning.
  history_records.[N].instance_id
    string    **Definition**：
    Instance ID.
    **Range**：
    The value can contain 36 characters. Only letters and digits are allowed.
  history_records.[N].instance_name
    string    **Definition**：
    Instance name.
    **Range**：
    N/A
  history_records.[N].begin_time
    integer    **Definition**：
    Alarm start time.
    **Range**：
    The time is a UNIX timestamp (ms), for example, 1603131199000.
  history_records.[N].update_time
    integer    **Definition**：
    Time when the alarm status changed.
    **Range**：
    The time is a UNIX timestamp (ms), for example, 1603131199000.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "history_records": [
    {
      "alarm_id": "al1603131199286dzxpqK3Ez",
      "alarm_type": "EVENT.SYS",
      "begin_time": "2022-06-22T16:38:02+08:00",
      "instance_id": "d8e6ca5a624745bcb546a227aa3ae1cfin14",
      "instance_name": "gauss_test",
      "level": "critical",
      "name": "Insufficient disk resources",
      "status": "alarm",
      "update_time": "2022-06-22T16:38:02+08:00"
    },
    {
      "alarm_id": "al1603131199286dzxpqK3Ez",
      "alarm_type": "EVENT.SYS",
      "begin_time": "2022-06-22T16:38:02+08:00",
      "instance_id": "d8e6ca5a624745bcb546a227aa3ae1cfin14",
      "instance_name": "gauss_test",
      "level": "critical",
      "name": "Insufficient disk resources",
      "status": "alarm",
      "update_time": "2022-06-22T16:38:02+08:00"
    }
  ],
  "total_count": 50
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
