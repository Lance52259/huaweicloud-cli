# ListAlarms

This API is used to query the server alarm list.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/physicalservers/alarms`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_level
    optional    integer    query    Alarm severity, which can be **1** (critical), ** 2** (major), **3** (minor), or **4** (informational).
  --alarm_record_id
    optional    string    query    Alarm record ID, which starts with **ah** and is followed by 22 characters, including letters and digits.
  --alarm_status
    optional    string    query    Alarm status. The value can be **ok**, **alarm**, or **invalid**.
  --alarm_type
    optional    string    query    Alarm type.
  --from
    optional    string    query    Time when an alarm was generated. The value of **from** must be less than that of **to**.
  --limit
    optional    integer    query    Page size.
  --offset
    optional    integer    query    Pagination offset.
  --resource_id
    optional    string    query    Alarm resource ID. Multiple values can be separated by commas (,).
  --to
    optional    string    query    Alarm end time. The value of **from** must be less than that of **to**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudDC ListAlarms --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudDC ListAlarms --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alarm_level": 1,
    "alarm_record_id": "value",
    "alarm_status": "value",
    "alarm_type": "value",
    "from": "value",
    "limit": 1,
    "offset": 1,
    "resource_id": "value",
    "to": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudDC ListAlarms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  alarms.[N].alarm_record_id
    string    Alarm record ID.
  alarms.[N].alarm_id
    string    Alarm ID.
  alarms.[N].alarm_name
    string    Alarm name.
  alarms.[N].alarm_status
    string    Alarm status.
  alarms.[N].alarm_level
    integer    Alarm severity.
  alarms.[N].begin_time
    integer    Alarm start time, which is a unix time stamp.
  alarms.[N].end_time
    integer    Alarm end time, which is a unix timestamp.
  alarms.[N].last_alarm_time
    integer    Last alarm generation time, which is a unix timestamp.
  alarms.[N].metric.metric_name
    string    Metric name of a resource. The name must start with a letter and contain only letters, digits, and underscores (_). The length ranges from 1 to 64 characters. For example, the ECS metric **cpu_util** indicates the CPU usage of the ECS. The DDS metric **mongo001_command_ps** indicates the command execution frequency. For details about the metric name of each service, see [Service Metric Name](https://support.huaweicloud.com/intl/en-us/usermanual-ces/en-us_topic_0202622212.html).
  alarms.[N].metric.dimensions.[N].name
    string    Dimension of a resource. For example, the dimension of an ECS can be **instance_id**. A maximum of four dimensions are supported. For the metric dimension of each resource, see [Service Metric Dimension] (https://support.huaweicloud.com/intl/en-us/usermanual-ces/en-us_topic_0202622212.html).
  alarms.[N].metric.dimensions.[N].value
    string    Resource dimension value, which is an instance ID, for example, **4270ff17-aba3-4138-89fa-820594c39755**.
  count
    integer    Total alarms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarms": [
    {
      "alarm_id": "string",
      "alarm_level": 0,
      "alarm_name": "string",
      "alarm_record_id": "string",
      "alarm_status": "string",
      "begin_time": 0,
      "end_time": 0,
      "last_alarm_time": 0,
      "metric": {
        "dimensions": [
          {
            "name": "string",
            "value": "string"
          }
        ],
        "metric_name": "string"
      }
    }
  ],
  "count": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
