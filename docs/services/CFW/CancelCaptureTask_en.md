# CancelCaptureTask

This API is used to cancel a packet capture task.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/capture-task/stop`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --task_id
    required    string    body    Packet capture task ID, which can be obtained by calling the [API for querying packet capture tasks](ListCaptureTask.xml). Find the value in **data.records.task_id** (The period [.] is used to separate different levels of objects).
```

## Examples

```bash
hcloud CFW CancelCaptureTask --cli-profile=profileName --project_id=value --fw_instance_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Firewall ID.
  data.name
    string    Firewall name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "ebf891cd-2163-48a0-9963-6309f99dd3c4",
    "name": "test"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
