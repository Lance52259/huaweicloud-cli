# CreateNatGatewayTag

- This API is used to add a tag to a public NAT gateway. A resource can have up to 20 tags.

- Service: NAT (NAT)
- API Version: v2
- Request: `POST /v3/{{project_id}}/nat_gateways/{{nat_gateway_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --nat_gateway_id
    required    string    path    Specifies the public NAT gateway ID.
  --tag.key
    required    string    body    Specifies the tag key. A key can contain up to 128 Unicode characters. **key** cannot be left blank. A key cannot contain ASCII characters (0–31 decimal) nor the following characters:=*<>\,|/
  --tag.value
    required    string    body    Specifies the tag value. Each value can contain up to 255 Unicode characters and can be an empty string. A value cannot contain ASCII characters (0–31 decimal) nor the following characters:=*<>\,|/
```

## Examples

```bash
hcloud NAT CreateNatGatewayTag --cli-profile=profileName --project_id=value --nat_gateway_id=value --tag.key=value --tag.value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
