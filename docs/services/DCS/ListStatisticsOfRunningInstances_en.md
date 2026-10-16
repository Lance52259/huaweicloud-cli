# ListStatisticsOfRunningInstances

This API is used to query the statistics of all DCS instances that are in the **Running** state.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/statistic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DCS ListStatisticsOfRunningInstances --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  statistics.[N].input_kbps
    string    Incoming traffic (kbit/s) of the DCS instance.
  statistics.[N].output_kbps
    string    Outgoing traffic (kbit/s) of the DCS instance.
  statistics.[N].instance_id
    string    Instance ID.
  statistics.[N].keys
    integer    Number of data records stored in the cache.
  statistics.[N].used_memory
    integer    Used memory size in MB.
  statistics.[N].max_memory
    integer    Total memory size in MB.
  statistics.[N].cmd_get_count
    integer    Number of times the GET command is run.
  statistics.[N].cmd_set_count
    integer    Number of times the SET command is run.
  statistics.[N].used_cpu
    string    Percentage of CPU usage.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "statistics": [
    {
      "cmd_get_count": 0,
      "cmd_set_count": 0,
      "input_kbps": "0.0",
      "instance_id": "e008652d-18e0-43ff-924e-072261e0372a",
      "keys": 0,
      "max_memory": 460,
      "output_kbps": "0.0",
      "used_cpu": "0.0",
      "used_memory": 0
    },
    {
      "cmd_get_count": 0,
      "cmd_set_count": 0,
      "input_kbps": "0.0",
      "instance_id": "c577a1eb-33b7-42c7-8231-ad32358599ac",
      "keys": 0,
      "max_memory": 460,
      "output_kbps": "0.0",
      "used_cpu": "0.0",
      "used_memory": 0
    },
    {
      "cmd_get_count": 0,
      "cmd_set_count": 0,
      "input_kbps": "0.03",
      "instance_id": "e8b98471-55d5-4695-b0bb-8f336a98e207",
      "keys": 0,
      "max_memory": 460,
      "output_kbps": "1.19",
      "used_cpu": "0.0",
      "used_memory": 0
    },
    {
      "cmd_get_count": 0,
      "cmd_set_count": 0,
      "input_kbps": "0.0",
      "instance_id": "bc61c690-4b34-4cbe-9ce3-11246aea7aba",
      "keys": 0,
      "max_memory": 6963,
      "output_kbps": "0.0",
      "used_cpu": "0.0",
      "used_memory": 0
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
