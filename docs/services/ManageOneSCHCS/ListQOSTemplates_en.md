# ListQOSTemplates

Querying QoS Specification List.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/qostemplates`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --limit
    optional    string    query    Indicates the number of data records displayed on each page. The value must be a positive integer.
  --name
    optional    string    query    Indicates the QoS specification name.
  --priority
    optional    string    query    Indicates the priority.
  --start
    optional    string    query    Indicates the start position of the query. The value must be a non-negative integer.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListQOSTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListQOSTemplates --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": "value",
    "name": "value",
    "priority": "value",
    "start": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListQOSTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "qos_templates": [
    {
      "accept_average_bandwidth": 4000,
      "accept_burst_size": 4000,
      "accept_max_bandwidth": 4000,
      "id": "0",
      "name": "qos-default",
      "priority": 2,
      "send_average_bandwidth": 4000,
      "send_burst_size": 4000,
      "send_max_bandwidth": 4000
    }
  ],
  "total": 0
}
```

## Common Error Codes

No built-in error code data for this service.
