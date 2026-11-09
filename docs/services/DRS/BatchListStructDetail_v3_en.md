# BatchListStructDetail

This API is used to query details about DR initialization objects in batches by task ID.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/{{type}}/batch-struct-detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --type
    required    string    path    Supported migration object types.
  --jobs.[N]
    required    array<string>    body    Querying task details in batches.
  --page_req.cur_page
    optional    integer    body    Current page number, which cannot exceed the maximum number of pages.
  --page_req.per_page
    optional    integer    body    Number of items on each page. If this parameter is set to 0, all items are obtained.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchListStructDetail/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchListStructDetail/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {}
    ],
    "page_req": {
      "cur_page": 0,
      "per_page": 0
    }
  },
  "path": {
    "project_id": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchListStructDetail/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  results.[N].job_id
    string    Task ID.
  results.[N].error_code
    string    Error code.
  results.[N].error_message
    string    Error message.
  results.[N].struct_detail.total_record
    integer    Total number of tasks.
  results.[N].struct_detail.create_time
    string    Data generation time.
  results.[N].struct_detail.list.[N].progress
    integer    Progress.
  results.[N].struct_detail.list.[N].src_DB
    string    Source database name.
  results.[N].struct_detail.list.[N].src_TB
    string    Source object name.
  results.[N].struct_detail.list.[N].dst_DB
    string    Destination database name.
  results.[N].struct_detail.list.[N].dst_TB
    string    Destination object name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "results": [
    {
      "job_id": "8d0e8e36-a618-490d-8a46-8c61ac9jb502",
      "struct_detail": {
        "create_time": "1608429484785",
        "list": [
          {
            "dst_DB": "test1",
            "dst_TB": "test1",
            "progress": 100,
            "src_DB": "test1",
            "src_TB": "test1"
          }
        ],
        "total_record": 1
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
