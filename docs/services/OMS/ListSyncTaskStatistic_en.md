# ListSyncTaskStatistic

This API is used to query the statistics of a synchronization task, which includes the number of objects that are covered in synchronization requests, the number of objects that are successfully synchronized, the number of objects that fail to be synchronized, the number of objects that are skipped during synchronization, and the size of objects that are successfully synchronized. Currently, this API is available only in CN North-Beijing4 and CN East-Shanghai1.

- Service: OMS (OMS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/sync-tasks/{{sync_task_id}}/statistics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sync_task_id
    required    string    path    The synchronization task ID.
  --data_type
    required    string    query    Statistical data types. Multiple types of data must be separated by commas (,).
    REQUEST: indicates the number of objects covered in synchronization requests.
    SUCCESS: indicates the number of objects synchronized.
    FAILURE: indicates the number of objects failed to be synchronized.
    SKIP: indicates the number of objects skipped during synchronization.
    SIZE: indicates the size of objects synchronized (in bytes).
  --end_time
    required    integer    query    The end time for the query.
  --start_time
    required    integer    query    The start time for the query.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OMS ListSyncTaskStatistic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OMS ListSyncTaskStatistic --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "sync_task_id": "value"
  },
  "query": {
    "data_type": "value",
    "end_time": 1,
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud OMS ListSyncTaskStatistic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sync_task_id
    string    The synchronization task ID.
  statistic_time_type
    string    The statistics collection interval.
    Minimum length: 1 character
    Maximum length: 255 characters
    The value can be:
    	FIVE_MINUTES
    	ONE_HOUR
  statistic_datas.[N].data_type
    string    Statistical data types. REQUEST: indicates the number of objects requested to be synchronized. SUCCESS: indicates the number of objects synchronized. FAILURE: indicates the number of objects failed to be synchronized. SKIP: indicates the number of objects skipped during synchronization. SIZE: indicates the size of objects synchronized (in bytes).
    Minimum length: 1 character
    Maximum length: 255 characters
    The value can be:
    	REQUEST
    	SUCCESS
    	FAILURE
    	SKIP
    	SIZE
  statistic_datas.[N].data.[N].time_stamp
    integer    The timestamp.
  statistic_datas.[N].data.[N].statistic_num
    integer    The statistics.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "statistic_datas": [
    {
      "data": [
        {
          "statistic_num": 1,
          "time_stamp": 1700150400000
        },
        {
          "statistic_num": 20,
          "time_stamp": 1700151000000
        },
        {
          "statistic_num": 13,
          "time_stamp": 1700151300000
        },
        {
          "statistic_num": 12,
          "time_stamp": 1700151600000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700151900000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700152200000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700152500000
        },
        {
          "statistic_num": 12,
          "time_stamp": 1700152800000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700153100000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700153400000
        },
        {
          "statistic_num": 7,
          "time_stamp": 1700153700000
        },
        {
          "statistic_num": 13,
          "time_stamp": 1700154000000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700154300000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700154600000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700154900000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700155200000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700155500000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700155800000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700156100000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700156400000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700156700000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700157000000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700157300000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700157600000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700157900000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700158200000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700158500000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700158800000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700159100000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700159400000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700159700000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700160000000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700160300000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700160600000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700160900000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700161200000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700161500000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700161800000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700162100000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700162400000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700162700000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700163000000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700163300000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700163600000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700163900000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700164200000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700164500000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700164800000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700165100000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700165400000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700165700000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700166000000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700166300000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700166600000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700166900000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700167200000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700167500000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700167800000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700168100000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700168400000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700168700000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700169000000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700169300000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700169600000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700169900000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700170200000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700170500000
        },
        {
          "statistic_num": 13,
          "time_stamp": 1700170800000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700171100000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700171400000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700171700000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700172000000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700172300000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700172600000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700172900000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700173200000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700173500000
        },
        {
          "statistic_num": 12,
          "time_stamp": 1700173800000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700174100000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700174400000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700174700000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700175000000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700175300000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700175600000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700175900000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700176200000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700176500000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700176800000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700177100000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700177400000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700177700000
        },
        {
          "statistic_num": 12,
          "time_stamp": 1700178000000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700178300000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700178600000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700178900000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700179200000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700179500000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700179800000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700180100000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700180400000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700180700000
        },
        {
          "statistic_num": 12,
          "time_stamp": 1700181000000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700181300000
        },
        {
          "statistic_num": 12,
          "time_stamp": 1700181600000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700181900000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700182200000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700182500000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700182800000
        },
        {
          "statistic_num": 11,
          "time_stamp": 1700183100000
        },
        {
          "statistic_num": 10,
          "time_stamp": 1700183400000
        },
        {
          "statistic_num": 9,
          "time_stamp": 1700183700000
        },
        {
          "statistic_num": 8,
          "time_stamp": 1700184000000
        },
        {
          "statistic_num": 1,
          "time_stamp": 1700188200000
        }
      ],
      "data_type": "REQUEST"
    }
  ],
  "statistic_time_type": "FIVE_MINUTES",
  "sync_task_id": "4fb05cd2-c94e-44e4-a07f-e65a2f01ebcb"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
