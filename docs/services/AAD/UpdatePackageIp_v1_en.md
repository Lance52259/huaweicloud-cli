# UpdatePackageIp

Updating Package's Protected Ips

- Service: AAD (AAD)
- API Version: v1
- Request: `POST /v1/cnad/packages/{{package_id}}/protected-ips`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --package_id
    required    string    path    package id
  --protected_ip_list.[N].id
    required    string    body    the id of protected ip
  --protected_ip_list.[N].ip
    required    string    body    protected ip
  --protected_ip_list.[N].type
    required    string    body    -
  --protected_ip_list.[N].name
    optional    string    body    name
```

## Examples

1. Run `hcloud AAD UpdatePackageIp/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AAD UpdatePackageIp/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "protected_ip_list": [
      {
        "id": "value",
        "ip": "value",
        "name": "value",
        "type": "value"
      }
    ]
  },
  "path": {
    "package_id": "value"
  }
}
```

```bash
hcloud AAD UpdatePackageIp/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
