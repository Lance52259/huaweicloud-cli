# ShowKafkaRebalanceLog

This API is used to query rebalancing log details of a Kafka instance.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/kafka/{{project_id}}/instances/{{instance_id}}/log/rebalance-log`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud Kafka ShowKafkaRebalanceLog --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Log ID.
    **Range**
    N/A
  instance_id
    string    **Definition**
    Instance ID.
    **Range**
    N/A
  status
    string    **Definition**
    Rebalancing logging status.
    **Range**
    - OPEN: Rebalancing logging is enabled.
    - CLOSE: Rebalancing logging is disabled.
    - OPENING: Rebalancing logging is being enabled.
    - CLOSING: Rebalancing logging is being disabled.
  log_stream_id
    string    **Definition**
    Log stream ID.
    **Range**
    N/A
  log_group_id
    string    **Definition**
    Log group ID.
    **Range**
    N/A
  dashboard_id
    string    **Definition**
    Dashboard ID.
    **Range**
    N/A
  log_type
    string    **Definition**
    Log type.
    **Range**
    N/A
  log_file_name
    string    **Definition**
    Log file name.
    **Range**
    N/A
  created_at
    integer    **Definition**
    Creation time.
    **Range**
    N/A
  updated_at
    integer    **Definition**
    Update time.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": 1724918488060,
  "dashboard_id": null,
  "id": "b430433d91233c4901919d27719d0a72",
  "instance_id": "2150dbb7-41a1-4265-9470-92ffd8790079",
  "log_file_name": "coordinator.log",
  "log_group_id": "d2388290-d99b-4903-9436-6d98aea40faf",
  "log_stream_id": "2150dbb7-41a1-4265-9470-92ffd8790079",
  "log_type": "REBALANCE",
  "status": "OPEN",
  "updated_at": 1724918488060
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DMS.00400800",
  "error_message": "Invalid parameters in the request."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
