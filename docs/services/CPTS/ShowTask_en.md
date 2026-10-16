# ShowTask

This API is used to query a task.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    integer    path    Task ID.
```

## Examples

```bash
hcloud CPTS ShowTask --cli-profile=profileName --project_id=value --task_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
        "case_id": 18393,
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
                  "name": "Msg-33419",
                  "protocol_type": 2,
                  "return_timeout": 5000,
                  "return_timeout_param": null,
                  "url": "https://www.huaweicloud.com"
                },
                "content_type": 2
              }
            ],
            "content_id": 0,
            "data": null,
            "data_type": 0,
            "index": 0,
            "is_disabled": false,
            "selected_temp_name": ""
          }
        ],
        "for_loop_params": [],
        "increase_setting": [],
        "name": "case",
        "sort": 1,
        "stages": [
          {
            "count": 1,
            "current_tps": 1,
            "current_user_num": 10,
            "end_time": 0,
            "issue_num": 10,
            "loop_count": 2,
            "max_duration": 30,
            "maximum": 3,
            "minimum": 1,
            "name": "Stage-pd44",
            "operate_mode": 0,
            "peak_load_kpis": {
              "average_response_time": {
                "comparison": "\u003c=",
                "value": 60000
              },
              "success_rate": {
                "comparison": "\u003e=",
                "value": 0
              }
            },
            "pressure_mode": 0,
            "ramp_up": 30,
            "start_time": 0,
            "step_duration": 30,
            "step_size": 1,
            "time": 60,
            "tps_value": 1,
            "voltage_regulating_mode": 0
          }
        ],
        "status": 1,
        "temp_id": 0
      }
    ],
    "create_time": "2022-09-20T14:23:42.87449+08:00",
    "description": "",
    "name": "task",
    "operate_mode": 2,
    "parallel": false,
    "project_id": 17543,
    "related_temp_running_data": [],
    "run_status": 2,
    "update_time": "2022-09-20T14:23:43.579707+08:00"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
