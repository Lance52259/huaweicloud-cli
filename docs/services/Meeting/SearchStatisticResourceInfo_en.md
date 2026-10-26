# SearchStatisticResourceInfo

* This API is used to query the usage of purchased meeting resources in an enterprise by day or month.
* Permission role = Premium/Standard edition enterprise + Administrator.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/metrics/dashboard/statistic/resource/info`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --category
    required    string    query    Query category. The options are as follows:
    * used_vmr_info: usage of purchased cloud meeting rooms.
    * used_live_info: usage of purchased live broadcast ports.
    * used_record_info: usage of the purchased recording storage space.
    * used_pstn_info: usage of the purchased PSTN call duration.
  --endTime
    required    string    query    End time of the query. The format depends on the value of timeUnit.
    * When timeUnit is set to D, the format is yyyy-MM-dd. In this case, the interval between startTime and endTime cannot exceed 31 days.
    * When timeUnit is set to M, the format is yyyy-MM. In this case, the interval between startTime and endTime cannot exceed 12 months.
  --startTime
    required    string    query    Start time of the query. The format depends on the value of timeUnit.
    * When timeUnit is set to D, the format is yyyy-MM-dd. In this case, the interval between startTime and endTime cannot exceed 31 days.
    * When timeUnit is set to M, the format is yyyy-MM. In this case, the interval between startTime and endTime cannot exceed 12 months.
  --timeUnit
    required    string    query    Query time dimension. The options are as follows:
    * D: by day.
    * M: by month.
  --limit
    optional    integer    query    Number of records to be queried.
    * Value range: 1 to 500. The default value is 20.
  --offset
    optional    integer    query    Query offset.
    * The value is greater than or equal to 0.
    If the value is * greater than or equal to the maximum number of records, the data on the last page is returned.
    The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting SearchStatisticResourceInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting SearchStatisticResourceInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "category": "value",
    "endTime": "value",
    "limit": 1,
    "offset": 1,
    "startTime": "value",
    "timeUnit": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting SearchStatisticResourceInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of records.
  limit
    integer    Number of queried records.
  offset
    integer    Query offset.
  data.[N].time
    string    Date/Month.
  data.[N].vmrParties
    string    Number of participants in cloud meeting rooms.
    This parameter is valid only when category is set to used_vmr_info.
  data.[N].maxConcurrencyVmrCount
    string    Number of concurrent cloud meeting rooms.
    This parameter is valid only when category is set to used_vmr_info.
  data.[N].livePortUsedCount
    string    Number of used live broadcast ports.
    This parameter is valid only when category is set to used_live_info.
  data.[N].recordUsedSize
    string    Used recording storage space, in GB.
    This parameter is valid only when category is set to used_record_info.
  data.[N].pstnUsedDuration
    string    PSTN call duration, in minutes.
    This parameter is valid only when category is set to used_pstn_info.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 3,
  "data": [
    {
      "recordUsedSize": "0.23",
      "time": "2021-03-18"
    },
    {
      "recordUsedSize": "4035.24",
      "time": "2021-03-19"
    },
    {
      "recordUsedSize": "4036.24",
      "time": "2021-03-20"
    }
  ],
  "limit": 10,
  "offset": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "MBI.104000001",
  "error_msg": "The mandatory parameter is missing."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "MBI.0000000004",
  "error_msg": "Illegal request."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "MBI.104030001",
  "error_msg": "Insufficient permissions, non-flagship enterprise."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "MBI.105000001",
  "error_msg": "The server is busy."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
