# AddWorkloadPlanStage

This API is used to add a workload plan stage.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/workload/plans/{{plan_id}}/stages`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --plan_id
    required    string    path    Workload plan ID
  --workload_plan_stage.day
    optional    string    body    Date.
  --workload_plan_stage.end_time
    optional    string    body    End time.
  --workload_plan_stage.month
    optional    string    body    Month.
  --workload_plan_stage.queue_list.[N].queue_name
    optional    string    body    Resource pool name
  --workload_plan_stage.queue_list.[N].queue_resources.[N].resource_description
    optional    string    body    Additional resource description
  --workload_plan_stage.queue_list.[N].queue_resources.[N].resource_name
    optional    string    body    Resource name
  --workload_plan_stage.queue_list.[N].queue_resources.[N].resource_value
    optional    integer    body    Resource attribute value
  --workload_plan_stage.queue_list.[N].queue_resources.[N].value_unit
    optional    string    body    Resource attribute unit
  --workload_plan_stage.stage_name
    optional    string    body    Plan stage name.
  --workload_plan_stage.start_time
    optional    string    body    Start time.
```

## Examples

1. Run `hcloud DWS AddWorkloadPlanStage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS AddWorkloadPlanStage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "workload_plan_stage": {
      "day": "value",
      "end_time": "value",
      "month": "value",
      "queue_list": [
        {
          "queue_name": "value",
          "queue_resources": [
            {
              "resource_description": "value",
              "resource_name": "value",
              "resource_value": 1,
              "value_unit": "value"
            }
          ]
        }
      ],
      "stage_name": "value",
      "start_time": "value"
    }
  },
  "path": {
    "cluster_id": "value",
    "plan_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS AddWorkloadPlanStage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  workload_res_code
    integer    Response code
  workload_res_str
    string    Response message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "workload_res_code": 0,
  "workload_res_str": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
