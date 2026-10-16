# ShowJobDetail

This API is used to obtain information about a task with a specified ID in the task center.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/jobs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    query    Task ID.
```

## Examples

```bash
hcloud DDS ShowJobDetail --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job.id
    string    Task ID.
  job.name
    string    Task name.
  job.status
    string    Task execution status.
  job.created
    string    Creation time in the "yyyy-mm-ddThh:mm:ssZ" format.
  job.ended
    string    End time in the "yyyy-mm-ddThh:mm:ssZ" format.
  job.progress
    string    Task execution progress.
  job.instance.id
    string    Instance ID.
  job.instance.name
    string    DB instance name.
  job.fail_reason
    string    Task failure information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job": {
    "created": "2021-07-12T09:22:04+0000",
    "ended": "2021-07-12T10:10:13+0000",
    "fail_reason": null,
    "id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae",
    "instance": {
      "id": "d87f5b33049144ec95f0cab0a5f22cfbin02",
      "name": "dds-5ff4"
    },
    "name": "Create_MongoDB",
    "progress": "100%",
    "status": "Completed"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
