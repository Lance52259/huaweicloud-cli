# UpgradeInstance

This API is used to upgrading the kernel of an instance.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/kafka/instances/{{instance_id}}/upgrade`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --execute_at
    optional    integer    body    Schedule time. The value is a UNIX timestamp, in ms.
  --is_schedule
    optional    boolean    body    Whether the task is scheduled. If no, **is_schedule** and **execute_at** can be left blank. If yes, **is_schedule** is **true** and **execute_at** must be specified.
```

## Examples

```bash
hcloud Kafka UpgradeInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**
    ID of an instance upgrade task.
    **Range**
    N/A
  schedule_id
    string    **Definition**
    ID of an instance upgrade scheduling task.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": null,
  "schedule_id": "93b94287-728d-4bb1-a158-cb66cb0854e7"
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
