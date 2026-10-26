# UpdateKeypairDescription

This API is used to update the description of an SSH key pair.

- Service: KPS (KPS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/keypairs/{{keypair_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keypair_name
    required    string    path    Key pair name.
  --keypair.description
    required    string    body    Description
```

## Examples

```bash
hcloud KPS UpdateKeypairDescription --cli-profile=profileName --project_id=value --keypair_name=value --keypair.description=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "KPS.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
