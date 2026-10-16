# CountOtherResource

Query the number of offline IDC resources

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/other-resources/count`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --agent_state
    optional    string    query    Agent status
  --create_since
    optional    string    query    The start date in the creation time, referencing the ISO8601 standard format
  --create_until
    optional    string    query    The end date in the creation time, referenced to the ISO8601 standard format.
  --ip
    optional    string    query    Private IP
  --is_delegate_domain
    optional    boolean    query    delegate domain
  --is_delegated
    optional    boolean    query    delegated
  --name_list
    optional    array<string>    query    Resource Name, Supports Fuzzy Search
  --os_type
    optional    string    query    Operating System
  --os_version_list
    optional    string    query    OS version
  --region_id
    optional    string    query    region id
  --type
    optional    string    query    Resource Type
```

## Examples

1. Run `hcloud COC CountOtherResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CountOtherResource --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "agent_state": "value",
    "create_since": "value",
    "create_until": "value",
    "ip": "value",
    "is_delegate_domain": true,
    "is_delegated": true,
    "name_list": [
      "value1"
    ],
    "os_type": "value",
    "os_version_list": "value",
    "region_id": "value",
    "type": "value"
  }
}
```

```bash
hcloud COC CountOtherResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    Total number of IDC offline resources
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": 99
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
