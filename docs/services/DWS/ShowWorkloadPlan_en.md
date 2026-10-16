# ShowWorkloadPlan

This API is used to query details about a workload plan.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/workload/plans/{{plan_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --plan_id
    required    string    path    Workload plan ID
```

## Examples

```bash
hcloud DWS ShowWorkloadPlan --cli-profile=profileName --project_id=value --cluster_id=value --plan_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  workload_res_code
    integer    Status code.
  workload_res_str
    string    Result description.
  workload_plan.status
    integer    Plan Status
  workload_plan.project_id
    string    Project ID
  workload_plan.cluster_id
    string    Cluster ID
  workload_plan.plan_id
    string    Plan ID
  workload_plan.plan_name
    string    Plan name
  workload_plan.current_stage
    string    Current plan stage
  workload_plan.logical_cluster_name
    string    Name of the logical cluster
  workload_plan.stage_list.[N].month
    string    Month of the plan
  workload_plan.stage_list.[N].day
    string    Date of the plan
  workload_plan.stage_list.[N].plan_id
    string    Plan ID
  workload_plan.stage_list.[N].stage_id
    string    Plan stage ID
  workload_plan.stage_list.[N].stage_name
    string    Plan stage name
  workload_plan.stage_list.[N].start_time
    string    Plan start time
  workload_plan.stage_list.[N].end_time
    string    Plan end time
  workload_plan.stage_list.[N].next_valid_time
    string    Next validation time
  workload_plan.stage_list.[N].queue_list.[N].queue_name
    string    Resource pool name
  workload_plan.stage_list.[N].queue_list.[N].queue_resources.[N].resource_name
    string    Resource name
  workload_plan.stage_list.[N].queue_list.[N].queue_resources.[N].resource_value
    integer    Resource attribute value
  workload_plan.stage_list.[N].queue_list.[N].queue_resources.[N].value_unit
    string    Resource attribute unit
  workload_plan.stage_list.[N].queue_list.[N].queue_resources.[N].resource_description
    string    Additional resource description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "workload_plan": {
    "cluster_id": "862201cd-f822-4dbc-ae3b-c7b9d080eea6",
    "current_stage": "",
    "logical_cluster_name": "",
    "plan_id": "dde42d0c-38f7-4592-841d-5a16c5512408",
    "plan_name": "plan1",
    "project_id": "0536cdee2200d5912f7cc00b877980f1",
    "stage_list": [
      {
        "day": "4",
        "end_time": "23:59:59",
        "month": "4",
        "next_valid_time": "2024-04-04 00:00:00",
        "plan_id": "dde42d0c-38f7-4592-841d-5a16c5512408",
        "queue_list": [
          {
            "queue_name": "resource1",
            "queue_resources": [
              {
                "resource_description": "Workload Queue Memory Percent",
                "resource_name": "cpu",
                "resource_value": 1,
                "value_unit": "%"
              }
            ]
          }
        ],
        "stage_id": "00bc8bc5-c885-42e5-b205-80547d3f94c4",
        "stage_name": "stage2",
        "start_time": "00:00:00"
      }
    ],
    "status": 0
  },
  "workload_res_code": 0,
  "workload_res_str": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
