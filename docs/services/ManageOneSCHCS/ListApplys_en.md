# ListApplys

Query the application list that meet the query criteria.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/apply/v1.0/apply`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --limit
    optional    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 50. The default value is 10.
  --name
    optional    string    query    Application name. The maximum length is 128. (Deprecated. The combination of search_key and search_words is recommended.)
  --object_type
    optional    string    query    Application object type, order indicates the order type, workorder indicates the work order type.
  --search_key
    optional    string    query    Fuzzy match field, name indicates the to-do name, and object_id indicates the ID of the to-do object.
  --search_words
    optional    string    query    Fuzzy matching content. The maximum length is 128. This parameter is used together with search_key to transfer the content to be matched.
  --service_type
    optional    string    query    Application type, including order and work order. The maximum length is 64.
  --sort_dir
    optional    string    query    Sorting direction, asc indicates ascending order, and desc indicates descending order.
  --sort_key
    optional    string    query    Sorting field, create_time indicates the application time.
  --source_system
    optional    string    query    Source System. The maximum length is 10.
  --start
    optional    string    query    Indicates the start value for a pagination query. The value ranges from 0 to 999999999.The default value is 0.
  --status
    optional    string    query    Application task status. The maximum length is 50. Multiple values separated by commas (,) can be transferred. The options are as follows: approving,handling,completed,closed,canceled,draft.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListApplys --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListApplys --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": "value",
    "name": "value",
    "object_type": "value",
    "search_key": "value",
    "search_words": "value",
    "service_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "source_system": "value",
    "start": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListApplys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "applys": [
    {
      "cancel_req_body": "",
      "cancel_uri": "/rest/cancel",
      "create_time": "1732584602660",
      "creator_id": "a236bac9c36c403f96a8158b0fcf3665",
      "creator_name": "bss_admin",
      "detail_uri": "/mobasicframework",
      "finish_time": "1732584719748",
      "handler_name": "",
      "id": "9dc4421c-f11d-4f2c-9b92-354e0ba12c01",
      "last_remind_time": null,
      "name": "Account usage",
      "name_en": "Account usage",
      "object_id": "202411260930000868265",
      "object_type": "workorder",
      "organization_id": "e5ea561edc6646e087bed9e2fc1db9d6",
      "remind_flag": 1,
      "service_type": "31bd6653-43b2-45ba-a16c-e1eda86e9335",
      "service_type_name": "Account Management Ticket(Work Order)",
      "source_system": "sc",
      "status": "completed"
    }
  ],
  "total": 394
}
```

## Common Error Codes

No built-in error code data for this service.
