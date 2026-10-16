# ResizeInstance

This API is used to modify instance specifications.

[**Currently, this API can only be used to modify specifications of pay-per-use instances.**](tag:hws,hws_hk,ctc,cmcc,hws_eu)

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/extend`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --new_spec_code
    required    string    body    Specification ID after the change.
  --new_storage_space
    required    integer    body    Message storage space in GB after the change. Note that the disk capacity can only be set to an integer multiple of 100.
```

## Examples

```bash
hcloud RabbitMQ ResizeInstance --cli-profile=profileName --project_id=value --instance_id=value --new_spec_code=value --new_storage_space=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the specification modification task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "93b94287-728d-4bb1-a158-cb66cb0854e7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
