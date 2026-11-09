# ShowInstanceMonitorInfo

This API is used to obtain instance monitoring data.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/audit/{{instance_id}}/system/monitorinfo`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    **Constraints**
    N/A
    **Range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    **Default Value**:
    N/A
  --time.end_time
    optional    string    body    End time
  --time.start_time
    optional    string    body    Start time
  --time.time_range
    optional    string    body    Time range.
    - HALF_HOUR: half an hour
    - HOUR: 1 hour
    - THREE_HOUR: 3 hours
    - TWELVE_HOUR: 12 hours
    - DAY: 1 day
    - WEEK: 1 week
    - MONTH: one month
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DBSS ShowInstanceMonitorInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DBSS ShowInstanceMonitorInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "time": {
      "end_time": "2025-08-08 01:17:49",
      "start_time": "2025-08-08 01:17:49",
      "time_range": "WEEK"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DBSS ShowInstanceMonitorInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  disk_infos.data_available
    number    Available Data Disk
  disk_infos.data_total
    number    Total Data Disk Capacity
  disk_infos.data_use_percent
    integer    Data Disk Usage Percentage
  disk_infos.id
    string    Recording the ID
  disk_infos.swap_available
    number    Available Temporary Directory Space
  disk_infos.swap_total
    number    Total capacity of the temporary directory
  disk_infos.swap_use_percent
    integer    Usage percentage of the temporary directory
  disk_infos.system_available
    number    Available System Disks
  disk_infos.system_total
    number    System Disk
  disk_infos.system_use_percent
    integer    System Disk Usage Percentage
  disk_infos.time
    string    Time
  system_infos.[N].cpu_use
    number    CPU usage.
  system_infos.[N].id
    string    Record ID.
  system_infos.[N].mem_use
    number    Memory usage.
  system_infos.[N].time
    string    Time when data is recorded.
  traffic_infos.[N].id
    string    Record ID.
  traffic_infos.[N].rxmegabytes
    number    Number of bytes received per second
  traffic_infos.[N].time
    string    Time
  traffic_infos.[N].txmegabytes
    number    Number of bytes sent per second
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "disk_infos": {
    "data_available": 955.56,
    "data_total": 1006.85,
    "data_use_percent": 5,
    "id": null,
    "swap_available": 0,
    "swap_total": 0,
    "swap_use_percent": 0,
    "system_available": 13.47,
    "system_total": 18.59,
    "system_use_percent": 28,
    "time": "2025-08-19 14:50:00"
  },
  "system_infos": [
    {
      "cpu_use": 1,
      "id": null,
      "mem_use": 43.39,
      "time": "2025-08-18 16:00:00-2025-08-18 16:37:17"
    },
    {
      "cpu_use": 1,
      "id": null,
      "mem_use": 43.38,
      "time": "2025-08-18 16:37:17-2025-08-18 17:14:34"
    }
  ],
  "traffic_infos": [
    {
      "id": null,
      "rxmegabytes": 0.0125,
      "time": "2025-08-18 16:00:00-2025-08-18 16:37:17",
      "txmegabytes": 0.0125
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
