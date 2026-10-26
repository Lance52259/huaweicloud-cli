# CollectLog

This API is used to upload the logs of a migration task.

- Service: SMS (SMS)
- API Version: v3
- Request: `POST /v3/tasks/{{task_id}}/log`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --task_id
    required    string    path    The migration task ID.
  --log_bucket
    required    string    body    The bucket name.
```

## Examples

```bash
hcloud SMS CollectLog --cli-profile=profileName --task_id=value --log_bucket=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    Migration task logs were uploaded successfully.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
