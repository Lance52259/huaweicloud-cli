# ListLiveSampleLogs

This API is used to obtain live streaming logs by domain name. The log events are separated by vertical bars (|) and packaged at an interval of 5 minutes.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --end_time
    required    string    query    End time of the query time range. The value is in the format of YYYY-MM-DDTHH:mm:ssZ (UTC time). For example, if you want to query data generated until 16:00:00 on March 4, 2020 GMT+08:00, set this parameter to **2020-03-04T08:00:00Z**. The query time range cannot be longer than 7 days.
  --play_domain
    required    string    query    Streaming domain name.
  --start_time
    required    string    query    Start time of the query time range. The value is in the format of YYYY-MM-DDTHH:mm:ssZ (UTC time). For example, if you want to query data generated from 16:00:00 on March 4, 2020 GMT+08:00, set this parameter to **2020-03-04T08:00:00Z**. Only data of the last three months can be queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListLiveSampleLogs/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListLiveSampleLogs/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "play_domain": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListLiveSampleLogs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records that meet the search criteria.
  domain
    string    Streaming domain name.
  logs.[N].name
    string    Log file name, in the format of *{Domain}_{logStartTimeStamp}*.**log.gz**.
  logs.[N].url
    string    Link for downloading the log file.
  logs.[N].size
    integer    Log file size.
  logs.[N].start_time
    string    Start time of the logs in the log file (Beijing time).
  logs.[N].end_time
    string    End time of the logs in the log file (Beijing time).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain": "play.example.huawei.com",
  "logs": [
    {
      "end_time": "2020-03-04T16:04:59+08:00",
      "name": "play.example.huawei.com_20200304160000.log.gz",
      "size": 600,
      "start_time": "2020-03-04T16:00:00+08:00",
      "url": "https://xxxxxxxxx/play.example.huawei.com_20200304160000.log.gz"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
