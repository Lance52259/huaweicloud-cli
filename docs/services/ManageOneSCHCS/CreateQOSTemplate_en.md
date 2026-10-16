# CreateQOSTemplate

Creating a QoS Specification.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcvpc/qostemplates`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --accept_average_bandwidth
    required    integer    body    Indicates the average receiving bandwidth, in Mbit/s. The value ranges from 1 to 10000.
  --accept_burst_size
    required    integer    body    Indicates the burst receiving bandwidth, in Mbit/s. The value ranges from 1 to 10000.
  --accept_max_bandwidth
    required    integer    body    Indicates the peak receiving bandwidth, in Mbit/s. The minimum value is the value of accept_average_bandwidth. The maximum value is 10000.
  --name
    required    string    body    Indicates the QoS specification name.
  --priority
    required    integer    body    Indicates the sending priority. The value can be 7 (low), 5 (medium), or 2 (high). The default value is 5.
  --send_average_bandwidth
    required    integer    body    Indicates the average sending bandwidth, in Mbit/s. The value ranges from 1 to 10000.
  --send_burst_size
    required    integer    body    Indicates the burst sending bandwidth, in Mbit/s. The value ranges from 1 to 10000.
  --send_max_bandwidth
    required    integer    body    Indicates the peak sending bandwidth, in Mbit/s. The minimum value is the value of send_average_bandwidth. The maximum value is 10000.
```

## Examples

1. Run `hcloud ManageOneSCHCS CreateQOSTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateQOSTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "accept_average_bandwidth": 1,
    "accept_burst_size": 1,
    "accept_max_bandwidth": 1,
    "name": "value",
    "priority": 1,
    "send_average_bandwidth": 1,
    "send_burst_size": 1,
    "send_max_bandwidth": 1
  }
}
```

```bash
hcloud ManageOneSCHCS CreateQOSTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "qos_template_id": "2"
}
```

## Common Error Codes

No built-in error code data for this service.
