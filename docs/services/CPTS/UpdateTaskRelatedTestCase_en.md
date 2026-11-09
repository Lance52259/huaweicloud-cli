# UpdateTaskRelatedTestCase

This API is used to modify the case associated with the task.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/tasks/{{task_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    integer    path    Task ID.
  --case_id_list.[N]
    required    array<integer>    body    List of associated case IDs.
  --name
    required    string    body    Name.
  --operate_mode
    required    integer    body    Task mode. This parameter is reserved for compatibility with interfaces of earlier versions. The options are **0** (by duration), **1** (by count), and **2** (Both). The value is fixed to **2**.
  --parallel
    required    boolean    body    Parallel status that indicates whether test cases are executed in parallel during task execution. **true**: parallel execution; **false**: serial execution.
  --project_id
    required    integer    body    Project ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPTS UpdateTaskRelatedTestCase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS UpdateTaskRelatedTestCase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "case_id_list": [
      {}
    ],
    "name": "task",
    "operate_mode": 2,
    "parallel": false,
    "project_id": 17543
  },
  "path": {
    "project_id": "value",
    "task_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPTS UpdateTaskRelatedTestCase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "message": "success",
  "taskInfo": {
    "bench_concurrent": 100,
    "case_list": [
      {
        "case_id": 211751,
        "case_name": "Case name.",
        "case_type": 0,
        "contents": [
          {
            "conditions": null,
            "content": [
              {
                "content": {
                  "body_type": 0,
                  "bodys": [],
                  "check_end_length": null,
                  "check_end_str": null,
                  "check_end_type": null,
                  "connect_timeout": 5000,
                  "connect_type": 1,
                  "headers": [
                    {
                      "key": "Content-Type",
                      "value": "application/json"
                    }
                  ],
                  "http_version": "HTTP/1.1",
                  "method": "GET",
                  "name": "Msg-43147",
                  "protocol_type": 1,
                  "return_timeout": 5000,
                  "return_timeout_param": null,
                  "url": "https://www.huawei.com"
                },
                "content_type": 2
              }
            ],
            "content_id": 0,
            "data": null,
            "data_type": 0,
            "index": 0,
            "selected_temp_name": ""
          }
        ],
        "for_loop_params": [],
        "increase_setting": [],
        "sort": 1,
        "stages": [],
        "status": 1,
        "temp_id": 0,
        "user_replicas": 0
      },
      {
        "case_id": 213142,
        "case_name": "case_example",
        "case_type": 0,
        "contents": null,
        "for_loop_params": [],
        "increase_setting": [],
        "sort": 2,
        "stages": [],
        "status": 1,
        "temp_id": 0,
        "user_replicas": 0
      }
    ],
    "create_time": "2022-01-18T15:20:50.466972+08:00",
    "description": "",
    "name": "task",
    "operate_mode": 2,
    "parallel": false,
    "project_id": 122025,
    "related_temp_running_data": [],
    "run_status": 2,
    "update_time": "2022-01-20T15:00:44.284053+08:00"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
