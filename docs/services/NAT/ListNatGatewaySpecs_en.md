# ListNatGatewaySpecs

This API is used to query the specifications of public NAT gateways that can be created.

- Service: NAT (NAT)
- API Version: v2
- Request: `GET /v2/{{project_id}}/nat_gateway_specs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud NAT ListNatGatewaySpecs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  specs.[N]
    array<string>    Specifies the public NAT gateway specifications.
    The value can be:
    - 1: small, which supports a maximum of 10,000 SNAT connections
    - 2: medium, which supports a maximum of 50,000 SNAT connections
    - 3: large, which supports a maximum of 200,000 SNAT connections
    - 4: extra-large, which supports a maximum of 1,000,000 SNAT connections
    - 5: enterprise-class, which supports up to 10,000,000 SNAT connections.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  "1",
  "2",
  "3",
  "4"
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
