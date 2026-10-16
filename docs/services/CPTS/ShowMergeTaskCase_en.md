# ShowMergeTaskCase

This API is used for the case list of the task.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `GET /v2/{{project_id}}/task-run-infos/{{task_run_id}}/cases`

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
hcloud CPTS ShowMergeTaskCase --cli-profile=profileName --project_id=value --task_run_id=1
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
    "case_aw_info_list": [
      {
        "aw": [
          {
            "datumType": 0,
            "id": "7053151331402211329",
            "name": "request-example"
          }
        ],
        "awList": [
          {
            "awList": null,
            "caseAwId": "7053151331402211329",
            "datumType": 0,
            "name": "request-example",
            "transactionId": null
          }
        ],
        "caseAwId": "7053151331402211328",
        "caseUri": null,
        "case_uri_i": "83820",
        "datumType": 1,
        "id": "7053151331402211328",
        "name": "test-case",
        "taskExecId": "5206012",
        "taskId": "cn-north-7-69824",
        "testcaseId": "5206012",
        "transactionList": []
      }
    ],
    "err_message": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
