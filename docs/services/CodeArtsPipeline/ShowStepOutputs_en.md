# ShowStepOutputs

Show pipeline step execution outputs.

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v5/{{project_id}}/api/pipelines/{{pipeline_id}}/pipeline-runs/{{pipeline_run_id}}/steps/outputs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pipeline_id
    required    string    path    Pipeline ID
  --pipeline_run_id
    required    string    path    Pipeline running instance ID
  --step_run_ids
    optional    string    query    -
```

## Examples

```bash
hcloud CodeArtsPipeline ShowStepOutputs --cli-profile=profileName --project_id=value --pipeline_id=value --pipeline_run_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  current_system_time
    integer    **Parameter description**:
    Current system time.
    **Value range**:
    N/A
  step_outputs
    array    **Parameter description**:
    Step output list, which records the output ID and result information of each step.
    **Constraints**:
    N/A
  step_outputs.output_result
    array    **Parameter description**:
    Step output.
    **Value range**:
    None.
  step_outputs.output_result.key
    string    **Parameter description**:
    Step output key value.
    **Value range**:
    None.
  step_outputs.output_result.value
    object    **Parameter description**:
    Step output value.
    **Value range**:
    None.
  step_outputs.step_run_id
    string    **Definition:**
    Step ID.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current_system_time": 1709172421208,
  "step_outputs": [
    {
      "output_result": [
        {
          "key": "octopusJobname",
          "value": "6ed0e84338a248dda86088066ae79cf9"
        }
      ],
      "step_run_id": "655b2648971848eda0890d3bb0804b0b"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
