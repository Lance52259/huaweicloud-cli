# DeleteIpBlacklist

Delete the imported IP address blacklist of the traffic filtering function with a specified effective scope. For the standard edition, only the IP address blacklist whose effective scope is EIP is available. For the professional edition, the IP address blacklist whose effective scope is EIP and NAT is available.

- Service: CFW (CFW)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/ptf/ip-blacklist`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --effect_scope.[N]
    optional    array<integer>    body    Effective scope: **1** (the effective scope for deletion is EIP), **2** (the effective scope for deletion is NAT), **1,2** (the effective scope for deletion is EIP and NAT)
```

## Examples

1. Run `hcloud CFW DeleteIpBlacklist --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW DeleteIpBlacklist --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "effect_scope": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "fw_instance_id": "value"
  }
}
```

```bash
hcloud CFW DeleteIpBlacklist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
