# ListScriptJobs

Queries the work order list on multiple pages.
Filtering: creation start time, creation end time, and creator
The following information is returned: id, script name, region, creator, creation time, end time, total duration, and status.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/job/script/orders`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Internationalization flag. zh-cn indicates Chinese, and en-us indicates English.
  --x-project-id
    optional    string    header    Project ID. One project corresponds to one region.
  --x-user-profile
    optional    string    header    IAM5.0 user information
  --creator
    optional    string    query    Creator
  --end_time
    optional    integer    query    End time
  --limit
    optional    integer    query    Pagination parameter.
  --marker
    optional    integer    query    Pagination parameter.
  --start_time
    optional    integer    query    Start time
  --status
    optional    string    query    Service ticket status
    PROCESSING: The operation is in progress.
    ABNORMAL: abnormal
    PAUTE: paused
    CANCELED: canceled
    FINISHED: success
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListScriptJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListScriptJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "creator": "value",
    "end_time": 1,
    "limit": 1,
    "marker": 1,
    "start_time": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListScriptJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.total
    integer    Total number of rules
  data.data.[N].order_id
    integer    Primary key ID, corresponding to the primary key of job_order_do.
  data.data.[N].order_name
    string    Service ticket name.
  data.data.[N].execute_uuid
    string    This UUID is used when the list is redirected to the details page, which corresponds to execute_uuid of execute_data_do.
  data.data.[N].gmt_created
    integer    Creation time
  data.data.[N].gmt_finished
    integer    End Time
  data.data.[N].execute_costs
    integer    Execution duration in seconds.
  data.data.[N].creator
    string    Creator
  data.data.[N].status
    string    Service ticket status
  data.data.[N].properties.region_ids
    string    Region ID of the CloudCMDB service instance. There may be multiple region IDs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"data\": {\n        \"total\": 222,\n        \"data\": [\n            {\n                \"order_id\": 74,\n                \"order_name\": \"071201\",\n                \"execute_uuid\": \"SCT20230724201xxxxxxxxxxxx\",\n                \"gmt_created\": 1690200829451,\n                \"gmt_finished\": 1690200850293,\n                \"execute_costs\": 20842,\n                \"creator\": \"xxxxxxxxxxxcontainer1\",\n                \"status\": \"CANCELED\",\n                \"properties\": {\n                    \"region_ids\": \"cn-north-7\"\n                }\n            },\n            {\n                \"order_id\": 73,\n                \"order_name\": \"071201\",\n                \"execute_uuid\": \"SCT2023072411xxxxxxxxxxxxx\",\n                \"gmt_created\": 1690168434460,\n                \"gmt_finished\": 1690168443277,\n                \"execute_costs\": 8817,\n                \"creator\": \"xxxxxxxxxxxcontainer1\",\n                \"status\": \"FINISHED\",\n                \"properties\": {\n                    \"region_ids\": \"cn-north-7\"\n                }\n            },\n            {\n                \"order_id\": xx,\n                \"order_name\": \"xxx\",\n                \"execute_uuid\": \"SCT2023072217181xxxxxxxxxx\",\n                \"gmt_created\": 1690017490247,\n                \"gmt_finished\": null,\n                \"execute_costs\": null,\n                \"creator\": \"xxxxxxxxxxxcontainer1\",\n                \"status\": \"ABNORMAL\",\n                \"properties\": {\n                    \"region_ids\": \"cn-north-7\"\n                }\n            },\n            {\n                \"order_id\": 71,\n                \"order_name\": \"patch_730\",\n                \"execute_uuid\": \"SCT2023071915xxxxxxxxxxxxx\",\n                \"gmt_created\": 1689753553241,\n                \"gmt_finished\": 1689753579363,\n                \"execute_costs\": 26122,\n                \"creator\": \"xxxxxxxxxxxcontainer1\",\n                \"status\": \"FINISHED\",\n                \"properties\": {\n                    \"region_ids\": \"cn-north-7\"\n                }\n            },\n            {\n                \"order_id\": 70,\n                \"order_name\": \"111\",\n                \"execute_uuid\": \"SCT2023071915xxxxxxxxxxxxx\",\n                \"gmt_created\": 1689751168547,\n                \"gmt_finished\": null,\n                \"execute_costs\": null,\n                \"creator\": \"xxxxxxxxxxxcontainer1\",\n                \"status\": \"ABNORMAL\",\n                \"properties\": {\n                    \"region_ids\": \"cn-north-7\"\n                }\n            }\n        ]\n    }\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
