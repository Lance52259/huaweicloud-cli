# ShowQueue

This API is used by an application to query the details of a specific queue on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/amqp-queues/{{queue_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --queue_id
    required    string    path    **Parameter description**: queue ID, which uniquely identifies a queue.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
```

## Examples

```bash
hcloud IoTDA ShowQueue --cli-profile=profileName --project_id=value --queue_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  queue_id
    string    Unique queue ID.
  queue_name
    string    Queue name, which must be unique for the same tenant.
  create_time
    string    Time when the queue was created on the platform. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  last_modify_time
    string    Time when the queue was last modified on the platform. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "20190303T081011Z",
  "last_modify_time": "20190303T081011Z",
  "queue_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "queue_name": "myQueue0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
