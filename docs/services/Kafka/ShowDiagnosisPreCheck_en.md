# ShowDiagnosisPreCheck

This API is used to pre-check before diagnosing message stack.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/kafka/instances/{{instance_id}}/diagnosis-check`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --group
    required    string    query    Consumer group name.
  --topic
    required    string    query    Topic name.
```

## Examples

```bash
hcloud Kafka ShowDiagnosisPreCheck --cli-profile=profileName --project_id=value --instance_id=value --group=value --topic=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].name
    string    Pre-check item name.
  [N].reason
    string    Pre-check failure cause.
  [N].success
    boolean    Whether pre-check succeeded.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "name": "RAM",
    "reason": "1,2",
    "success": false
  },
  {
    "name": "CPU",
    "reason": "1,2",
    "success": false
  },
  {
    "name": "SUBSCRIPTION",
    "reason": "0,2",
    "success": false
  },
  {
    "name": "LAG",
    "reason": "{\"0\":10159908,\"1\":9768464,\"2\":9361706}",
    "success": false
  },
  {
    "name": "PRODUCE",
    "reason": "{\"1694571420000\":14.159}",
    "success": false
  }
]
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
