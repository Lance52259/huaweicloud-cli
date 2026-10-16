# CreateShrinkageJob

This API is used to decrease instance specifications.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/shrink`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    Message engine.
  --instance_id
    required    string    path    Instance ID.
  --new_broker_num
    optional    string    body    Number of brokers after the decrease.
```

## Examples

```bash
hcloud Kafka CreateShrinkageJob --cli-profile=profileName --project_id=value --engine=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for decreasing instance specifications.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "7c3ec20c-11de-4df9-acc0-7ef1dea25dfe"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
