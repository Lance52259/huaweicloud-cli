# ListDVS

Query the DVS list.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/dvswitchs`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
  --name
    optional    string    query    Indicates the DVS name which is case insensitive. Fuzzy query is supported. The value cannot be null or left empty.
  --type
    optional    string    query    Indicates the DVS type. Value 0 indicates the common mode. Value 2 indicates the SR-IOV passthrough mode. Value 4 indicates the user-mode switching mode.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListDVS --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListDVS --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "cloud_infra_id": "value",
    "name": "value",
    "type": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListDVS --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dvSwitchs": [
    {
      "description": "string",
      "is_igmp_snooping": true,
      "is_support_igmp": true,
      "mtu": 0,
      "name": "string",
      "port_group_num": 0,
      "qos_type": 0,
      "type": 0,
      "uri": "string",
      "urn": "string"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
