# ShowLockBlockingTrend

Query the lock blocking trend list.
Only SQL Server DB instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/lock-blocking/get-lock-blocking-trend`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --end_time
    required    integer    query    End time in Unix timestamp format, in milliseconds
  --start_time
    required    integer    query    Start time in Unix timestamp format, in milliseconds
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ShowLockBlockingTrend --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowLockBlockingTrend --skeleton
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
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ShowLockBlockingTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  interval_millis
    integer    Interval, in milliseconds
  trend_list.[N].collect_time
    integer    Collect time
  trend_list.[N].total_lock_blocking_count
    integer    Total number of lock blocking
  trend_list.[N].async_io_completion_count
    integer    Number of ASYNC_IO_COMPLETION
  trend_list.[N].async_network_io_count
    integer    Number of ASYNC_NETWORK_IO
  trend_list.[N].cxconsumer_count
    integer    Number of CXCONSUMER
  trend_list.[N].cxpacket_count
    integer    Number of CXPACKET
  trend_list.[N].dtc_count
    integer    Number of DTC
  trend_list.[N].lck_m_bu_count
    integer    Number of LCK_M_BU
  trend_list.[N].lck_m_is_count
    integer    Number of LCK_M_IS
  trend_list.[N].lck_m_iu_count
    integer    Number of LCK_M_IU
  trend_list.[N].lck_m_ix_count
    integer    Number of LCK_M_IX
  trend_list.[N].other_count
    integer    Number of other lock blocking types
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "interval_millis": 3600000,
  "trend_list": [
    {
      "async_io_completion_count": 0,
      "async_network_io_count": 0,
      "collect_time": 1766995200000,
      "cxconsumer_count": 0,
      "cxpacket_count": 0,
      "dtc_count": 0,
      "lck_m_bu_count": 0,
      "lck_m_is_count": 0,
      "lck_m_iu_count": 0,
      "lck_m_ix_count": 0,
      "other_count": 4,
      "total_lock_blocking_count": 4
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
