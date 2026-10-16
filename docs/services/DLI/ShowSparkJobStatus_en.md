# ShowSparkJobStatus

This API is used to obtain the execution status of a batch processing job.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v2.0/{{project_id}}/batches/{{batch_id}}/state`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --batch_id
    required    string    path    Parameter explanation: The ID of the batch processing job Example: 0a324461-d9d9-45da-a52a-3b3c7a3d809e
    Constraints and limitations: Match regular expression '^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$'string
    Value range: not have
    Default value: not have
```

## Examples

```bash
hcloud DLI ShowSparkJobStatus --cli-profile=profileName --project_id=value --batch_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Parameter explanation: The ID of the batch job is in UUID (Universal Unique Identifier) format Example: 0a324461-d9d9-45da-a52a-3b3c7a3d809e
    Constraints and limitations: not have
    Value range: not have
    Default value: not have
  state
    string    Parameter explanation: The status of batch processing tasks. Starting:
      Starting; Running:
        task in progress; Dead:
          The session has exited; Success:
            The session stops successfully; Recovering: recovering in progress
    Example: Success
    Constraints and limitations: not have
    Value range: Starting (batch job is starting) Running (batch job executing task) Dead (batch job has been exited) Success (batch job execution successful) Recovering (batch job is recovering)
    Default value: not have
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "string",
  "state": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
