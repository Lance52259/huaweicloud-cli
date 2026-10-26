# ShowSubJobHistoryAgentListV3

Viewing the agent list of a sub historical job.
|SLA Item|Definition|
|-----|-----|
|Request Success Rate| ≥99.9%|
|Availability|Tier 1|
|Data Consistency|Whether data is consistent (the inconsistency duration is shorter than 1 minute).|
|Throughput|60 times/minute|
|TP50 request delay|500 ms|
|TP99.9 request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/moautoops/v3/job-histories/{{jobHistoryId}}/agents`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --jobHistoryId
    required    string    path    Indicates the historical job ID.Digits,The maximum length is 19.
  --limit
    optional    integer    query    single page data volume, max number is 1000, the default value is 10.
  --offset
    optional    integer    query    offset, default offset is 0.
  --sortBy
    optional    string    query    Indicates the field for sorting, default sort column is 'name'. The options are as follows(name is device name):
    *  name
    *  ip
  --sortOrder
    optional    string    query    Indicates the sort order, default order is descending. The value can be:
    * desc(descending)
    * asc (ascending)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowSubJobHistoryAgentListV3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowSubJobHistoryAgentListV3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "jobHistoryId": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sortBy": "value",
    "sortOrder": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowSubJobHistoryAgentListV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agents": [
    {
      "agentId": "c8b07c71-0b9c-320a-9a2e-8d56631a17b6",
      "deviceName": "ManageOne-SMP01",
      "endTime": 1704197643200,
      "message": "",
      "startTime": 1704197643000,
      "status": "completed",
      "success": true
    },
    {
      "agentId": "c8b07c71-0b9c-320a-9a2e-8d56631a17b6",
      "deviceName": "ManageOne-SMP01",
      "endTime": 1704197643200,
      "message": "",
      "startTime": 1704197643000,
      "status": "completed",
      "success": true
    }
  ],
  "id": "1F661798DB8934DD98EFBDBD63000B25"
}
```

## Common Error Codes

No built-in error code data for this service.
