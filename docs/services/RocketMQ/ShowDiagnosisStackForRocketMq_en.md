# ShowDiagnosisStackForRocketMq

This API is used to query stack information.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/rocketmq/diagnosis/stack/{{stack_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --stack_id
    required    string    path    **Definition**
    Stack ID. It is obtained from the API for querying an instance diagnosis report.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud RocketMQ ShowDiagnosisStackForRocketMq --cli-profile=profileName --project_id=value --stack_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  thread_name
    string    **Definition**
    Thread name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  stack
    string    **Definition**
    Stack information of the client.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "stack": "xxxxxxxxxxxxxxxx",
  "thread_name": "name"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
