# UpdateNetworkCheckInfo

The API is called by the Agent to report network measurement information.

- Service: SMS (SMS)
- API Version: v3
- Request: `POST /v3/{{task_id}}/update-network-check-info`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    Task ID.
  --cpu_usage
    required    number    body    CPU usage (%).
  --evaluation_result
    required    string    body    The network evaluation result.
  --loss_percentage
    required    number    body    Packet loss rate (%).
  --mem_usage
    required    number    body    Memory usage (%).
  --migration_speed
    required    number    body    Bandwidth (Mbit/s).
  --network_delay
    required    number    body    Network latency (ms).
  --network_jitter
    required    number    body    Network jitter (ms).
  --destination_connectivity
    optional    boolean    body    The connectivity to the target server.
  --domain_connectivity
    optional    boolean    body    The connectivity to domain names.
```

## Examples

1. Run `hcloud SMS UpdateNetworkCheckInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS UpdateNetworkCheckInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cpu_usage": 1,
    "destination_connectivity": true,
    "domain_connectivity": true,
    "evaluation_result": "value",
    "loss_percentage": 1,
    "mem_usage": 1,
    "migration_speed": 1,
    "network_delay": 1,
    "network_jitter": 1
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud SMS UpdateNetworkCheckInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    The task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
