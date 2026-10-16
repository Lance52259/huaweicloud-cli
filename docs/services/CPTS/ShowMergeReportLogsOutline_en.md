# ShowMergeReportLogsOutline

This API is used to query report summary data.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `GET /v2/{{project_id}}/task-run-infos/{{task_run_id}}/reports/log-outline`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_run_id
    required    integer    path    Task running ID (report ID).
```

## Examples

```bash
hcloud CPTS ShowMergeReportLogsOutline --cli-profile=profileName --project_id=value --task_run_id=1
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
  "extend": null,
  "message": "success",
  "result": {
    "err_message": null,
    "outline": {
      "core_index": {
        "error_request_count": 0,
        "max_rps": 49,
        "max_users": 1,
        "request_count": 2560,
        "response_time": {
          "avg_response_time": 20.01,
          "avg_tp50": 20,
          "avg_tp90": 20,
          "max_response_time": 25,
          "min_response_time": 20
        },
        "rps": 46.55,
        "success_count": 2560,
        "success_rate": 100,
        "trans_tps": 46.55
      },
      "exception_response_sum": {
        "failed_assert": 0,
        "failed_others": 0,
        "failed_parsed": 0,
        "failed_refused": 0,
        "failed_timeout": 0
      },
      "network_traffic": {
        "avg_network_traffic": 6774.15,
        "max_down_stream": 4753,
        "max_network_traffic": 8428,
        "max_upstream": 3675,
        "min_network_traffic": 0
      },
      "response_code_details": [],
      "response_code_sum": {
        "sum1xx": 0,
        "sum2xx": 2560,
        "sum3xx": 0,
        "sum4xx": 0,
        "sum5xx": 0
      },
      "sla_statistic": null,
      "streaming_media": null,
      "task_basic_attribute": {
        "branch_id": null,
        "branch_name": null,
        "create_by": "paas_cpts_zwx419546",
        "iteration_uri": "BaseLine",
        "project_id": "294819",
        "protocols": [
          "HTTPS"
        ],
        "service_id": "394207",
        "stage": 1,
        "stage_name": "Alpha",
        "task_id": "cn-north-7-69707",
        "version_uri": null
      },
      "task_basic_execution_data": {
        "complete_num": 0,
        "duration": 55,
        "end_time": "2023-04-27T19:40:40+08:00",
        "executed_num": 0,
        "kpi_case_count": 1,
        "kpi_case_execute_count": 0,
        "kpi_case_pass_count": 0,
        "parallel": false,
        "pass_num": 0,
        "start_time": "2023-04-27T19:39:45+08:00",
        "task_status": 1,
        "total_num": 1,
        "vum": 1
      }
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
