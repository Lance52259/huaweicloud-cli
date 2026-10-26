# ShowDebugResult

This API is used to query debugging results.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v2/{{project_id}}/debug/tasks/batch-get`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --values.[N]
    optional    array<string>    body    Task ID list.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPTS ShowDebugResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS ShowDebugResult --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "values": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPTS ShowDebugResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  author
    string    Initiator.
  cases
    array    Case information.
  cases.error
    string    Error message about a case.
  cases.exec_finish
    string    Time when a case is completed.
  cases.exec_start
    string    Time when a case starts to be executed.
  cases.name
    string    Case name.
  cases.result
    string    Case debugging result.
  cases.task_id
    string    Task ID.
  cases.uri
    string    Case URI.
  create_time
    string    Time when a task is created.
  error_info
    string    Error message.
  group_name
    string    Test resource group name.
  project_id
    string    Project ID.
  region
    string    Region information.
  request_data
    string    Delivered information.
  script_type
    string    Script type.
  state
    string    Task status.
  task_id
    string    Task ID.
  task_name
    string    Task name.
  task_type
    string    Task type.
  test_suite_id
    string    Project ID.
  update_time
    string    Time when a task is updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "author": "52b5a18ae29f4d548241a4a248b91ed1",
  "cases": [
    {
      "error": null,
      "exec_finish": null,
      "exec_start": null,
      "name": "Creating a case.",
      "result": null,
      "task_id": "4ecd2fe2399a4f75b6f08ad5fce0ce2f",
      "uri": 45793
    }
  ],
  "create_time": "2023-11-14T11:25:35.000+00:00",
  "error_info": null,
  "group_name": 0,
  "project_id": "545b13e441bd4b879dbd4778f18a5f34",
  "region": "roma-dev-2-x86",
  "request_data": {
    "bodyFileLinks": [],
    "case_id": "45793",
    "domainId": "f15f785682b84e0ead429a6b3c7523d4",
    "domain_bind_rel": [
      {
        "domain": "www.baidu.com",
        "ips": [
          "71.160.79.104"
        ]
      }
    ],
    "enable_full_link": false,
    "pluginPath": "https://perftest-bucket.obsv3.roma-dev-2-x86.romadev2x86.ext.domain-example.com:443/roma-dev-2-x86/cpts-build/f15f785682b84e0ead429a6b3c7523d4/43037/0/case_45793_35ebdcbc3e2a08c200db0bf75b2964c38aac9f4a2ef018af98edb8101c92ea4c.so?AWSAccessKeyId=AJIRTGGBKOHWZAHTLZHA\u0026Expires=1700565934\u0026Signature=nqBIWmneyZ74HwTVaLzJ3efIHUE%3D",
    "regionId": "roma-dev-2-x86",
    "vars": []
  },
  "script_type": "GO",
  "state": "NEW",
  "task_id": "4ecd2fe2399a4f75b6f08ad5fce0ce2f",
  "task_name": "Create a case named **1699961134**.",
  "task_type": "CPTS",
  "test_suite_id": 43037,
  "update_time": "2023-11-14T11:25:35.000+00:00"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
