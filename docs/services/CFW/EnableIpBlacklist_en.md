# EnableIpBlacklist

Enable or disable the traffic filtering function. Currently, traffic filtering is implemented by importing an IP address blacklist.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/ptf/ip-blacklist/switch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --status
    required    integer    body    Enable or disable the IP address blacklist. **0**: disable; **1**: enable
```

## Examples

```bash
hcloud CFW EnableIpBlacklist --cli-profile=profileName --project_id=value --fw_instance_id=value --status=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
