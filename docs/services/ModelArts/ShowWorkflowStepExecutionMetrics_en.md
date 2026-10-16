# ShowWorkflowStepExecutionMetrics

This API is used to obtain the measurement information of a workflow node.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/workflows/{{workflow_id}}/executions/{{execution_id}}/step-executions/{{step_execution_id}}/metrics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --execution_id
    required    string    path    Workflow execution ID.
  --step_execution_id
    required    string    path    Execution ID of a step in a workflow.
  --workflow_id
    required    string    path    Workflow ID.
```

## Examples

```bash
hcloud ModelArts ShowWorkflowStepExecutionMetrics --cli-profile=profileName --project_id=value --execution_id=value --step_execution_id=value --workflow_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].created_at
    string    Creation time.
  [N].key
    string    Metrics.
  [N].title
    string    Metric title.
  [N].type
    string    Metric type.
  [N].data.{*}
    object    Metric data.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "created_at": "2022-11-03T17:30:49.735253+08:00",
    "data": {
      "x_axistrhrth": [
        {
          "title": "step",
          "value": [
            1,
            2,
            3,
            4,
            5
          ]
        },
        {
          "title": "timestamp",
          "value": [
            1667467812015,
            1667467817223,
            1667467822783,
            1667467828078,
            1667467833344
          ]
        }
      ],
      "y_axishdsfgsdvg": [
        {
          "title": "value",
          "value": [
            0.5,
            0.6,
            0.7,
            0.8,
            0.9
          ]
        }
      ],
      "z_wefwe": []
    },
    "key": "accuracy",
    "title": "accuracy",
    "type": "line chart"
  },
  {
    "created_at": "2022-11-03T17:30:49.009943+08:00",
    "data": {
      "x_axis": [
        {
          "title": "step",
          "value": [
            1,
            2,
            3,
            4,
            5
          ]
        },
        {
          "title": "timestamp",
          "value": [
            1667467811884,
            1667467817178,
            1667467822255,
            1667467827822,
            1667467833115
          ]
        }
      ],
      "y_axis": [
        {
          "title": "value",
          "value": [
            0.5,
            0.6,
            0.7,
            0.8,
            0.9
          ]
        }
      ]
    },
    "key": "loss",
    "title": "loss",
    "type": "line chart"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
