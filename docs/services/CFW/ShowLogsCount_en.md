# ShowLogsCount

Collect statistics on the number of logs, for example, the number of unsafe IP addresses.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/logs/count`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --item
    required    string    query    **Definition**
    Aggregation type.
    **Constraints**
    N/A
    **Range**
    **risk_ip**: number of accessed unsafe IP addresses
    **risk_host**: number of accessed unsafe domain names
    **open_port**: number of open ports
    **Default Value**
    N/A
  --end_time
    optional    integer    query    **Definition**
    End time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  --range
    optional    integer    query    **Definition**
    Time range.
    **Constraints**
    N/A
    **Range**
    **0** (last hour), **1** (last day), or **2** (last seven days)
    **Default Value**
    N/A
  --start_time
    optional    integer    query    **Definition**
    Start time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  --vgw_id
    optional    array<string>    query    **Definition**
    VGW ID
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud CFW ShowLogsCount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ShowLogsCount --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "fw_instance_id": "value",
    "item": "value",
    "range": 1,
    "start_time": 1,
    "vgw_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud CFW ShowLogsCount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.count
    integer    **Definition**
    Aggregation time point.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "count": 0
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200007",
  "error_msg": "Incorrect time range."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
