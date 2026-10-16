# ShowNatGatewayTag

- This API is used to query tags of a public NAT gateway.
- TMS uses this API to query all tags of a public NAT gateway.

- Service: NAT (NAT)
- API Version: v2
- Request: `GET /v3/{{project_id}}/nat_gateways/{{nat_gateway_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --nat_gateway_id
    required    string    path    Specifies the public NAT gateway ID.
```

## Examples

```bash
hcloud NAT ShowNatGatewayTag --cli-profile=profileName --project_id=value --nat_gateway_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Specifies the tag key. A key can contain up to 128 Unicode characters. **key** cannot be left blank. A key cannot contain ASCII characters (0–31 decimal) nor the following characters:=*<>\,|/
  tags.[N].value
    string    Specifies the tag value. Each value can contain up to 255 Unicode characters and can be an empty string. A value cannot contain ASCII characters (0–31 decimal) nor the following characters:=*<>\,|/
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    },
    {
      "key": "key2",
      "value": "value2"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
