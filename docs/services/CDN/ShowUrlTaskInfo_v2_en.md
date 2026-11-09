# ShowUrlTaskInfo

This API is used to query cache refreshing and preheating records. To use this API, submit a service ticket.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/contentgateway/url-tasks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --end_time
    optional    integer    query    Query end timestamp, in milliseconds. The default value is 00:00 of the next day. The end timestamp and start timestamp must be specified at the same time and the time span between them cannot exceed 24 hours.
  --file_type
    optional    string    query    File type. Possible values: **file** and **directory**.
  --limit
    optional    integer    query    Number of data records queried at a time. Maximum value: **100**. Default value: **10**.
  --offset
    optional    integer    query    Offset, which is the distance between a specific data field and the start data field. Default value: **0**.
  --start_time
    optional    integer    query    Query start timestamp, in milliseconds. The default value is 00:00 of the current day. The start timestamp and end timestamp must be specified at the same time and the time span between them cannot exceed 24 hours.
  --status
    optional    string    query    URL status. Possible values: **processing**, **succeed**, **failed**, **waiting**, **refreshing**, and **preheating**.
  --task_type
    optional    string    query    Task type. Possible values: **REFRESH** (cache refreshing) and **PREHEATING** (cache preheating).
  --url
    optional    string    query    URL refreshed or preheated.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ShowUrlTaskInfo/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowUrlTaskInfo/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "end_time": 1,
    "file_type": "value",
    "limit": 1,
    "offset": 1,
    "start_time": 1,
    "status": "value",
    "task_type": "value",
    "url": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ShowUrlTaskInfo/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of queried records.
  count
    integer    Total number of records queried on the current page.
  result.[N].id
    integer    URL ID.
  result.[N].url
    string    URL details.
  result.[N].status
    string    URL status. Possible values: **processing**, **succeed**, **failed**, **waiting**, **refreshing**, and **preheating**.
  result.[N].type
    string    Task type. Possible values: **REFRESH** (cache refreshing) and **PREHEATING** (cache preheating).
  result.[N].task_id
    integer    Task ID.
  result.[N].modify_time
    integer    Modification timestamp, in milliseconds.
  result.[N].create_time
    integer    Creation timestamp, in milliseconds.
  result.[N].file_type
    string    File type. Possible values: **file** and **directory**.
  result.[N].mode
    string    Directory refreshing mode. The options are **all** (refresh all resources in the directory) and **detect_modify_refresh** (refresh changed resources in the directory). The default value is **all**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 10,
  "result": [
    {
      "create_time": 1652325740318,
      "file_type": "file",
      "id": 8992619,
      "modify_time": 1652325742000,
      "status": "SUCCEED",
      "task_id": 407354,
      "type": "REFRESH",
      "url": "https://scxximwp.qqeixmbe.com/test.jpg"
    },
    {
      "create_time": 1652325708268,
      "file_type": "file",
      "id": 8992618,
      "modify_time": 1652325711000,
      "status": "SUCCEED",
      "task_id": 407353,
      "type": "REFRESH",
      "url": "https://obut8gmc.qqeixmbe.com/test.jpg"
    },
    {
      "create_time": 1652325708268,
      "file_type": "file",
      "id": 8992617,
      "modify_time": 1652325711000,
      "status": "SUCCEED",
      "task_id": 407353,
      "type": "REFRESH",
      "url": "https://scxximwp.qqeixmbe.com/test.jpg"
    },
    {
      "create_time": 1652325671917,
      "file_type": "file",
      "id": 8992616,
      "modify_time": 1652325672000,
      "status": "PROCESSING",
      "task_id": 407352,
      "type": "REFRESH",
      "url": "http://content-hw.autotest.com/autotest/DQCkkgmV"
    },
    {
      "create_time": 1652325671917,
      "file_type": "file",
      "id": 8992615,
      "modify_time": 1652325672000,
      "status": "PROCESSING",
      "task_id": 407352,
      "type": "REFRESH",
      "url": "http://content-hw.autotest.com/autotest/dQSF5jEx"
    },
    {
      "create_time": 1652325671917,
      "file_type": "file",
      "id": 8992614,
      "modify_time": 1652325672000,
      "status": "PROCESSING",
      "task_id": 407352,
      "type": "REFRESH",
      "url": "http://content-hw.autotest.com/autotest/quN2l1oh"
    },
    {
      "create_time": 1652325671917,
      "file_type": "file",
      "id": 8992613,
      "modify_time": 1652325672000,
      "status": "PROCESSING",
      "task_id": 407352,
      "type": "REFRESH",
      "url": "http://content-hw.autotest.com/autotest/Wgk3AKVu"
    },
    {
      "create_time": 1652325671917,
      "file_type": "file",
      "id": 8992612,
      "modify_time": 1652325672000,
      "status": "PROCESSING",
      "task_id": 407352,
      "type": "REFRESH",
      "url": "http://content-hw.autotest.com/autotest/jg1cv1vV"
    },
    {
      "create_time": 1652325671917,
      "file_type": "file",
      "id": 8992611,
      "modify_time": 1652325672000,
      "status": "PROCESSING",
      "task_id": 407352,
      "type": "REFRESH",
      "url": "http://content-hw.autotest.com/autotest/DTxFfv6f"
    },
    {
      "create_time": 1652325671917,
      "file_type": "file",
      "id": 8992610,
      "modify_time": 1652325672000,
      "status": "PROCESSING",
      "task_id": 407352,
      "type": "REFRESH",
      "url": "http://content-hw.autotest.com/autotest/g8QYHTY4"
    }
  ],
  "total": 31548
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
