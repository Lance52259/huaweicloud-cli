# ShowPublicIpType

Querying the PublicIp Type

- Service: EIP (EIP)
- API Version: v2
- Request: `GET /v2/{{project_id}}/publicip_types`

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
hcloud EIP ShowPublicIpType/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "publicip_types": [
    {
      "id": "143fe300-78bc-4e2b-ae4b-d7a2ae7f2197",
      "type": "5_bgp"
    },
    {
      "id": "71d56cb8-e86e-403b-8ace-8551ff075986",
      "type": "5_test"
    },
    {
      "id": "985579ea-be40-409e-82b0-68d8acc10865",
      "type": "5_union"
    },
    {
      "id": "caaef6af-6662-45b0-bd55-519673265a42",
      "type": "5_telcom"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
