# DeletePrivateNatTag

- This API is idempotent.
- When a tag is deleted, the tag character set is not verified. Before calling this API, encode the API URL. If the key of the tag to be deleted does not exist, 404 is displayed. The tag key cannot be left blank or be an empty string.

- Service: NAT (NAT)
- API Version: v2
- Request: `DELETE /v3/{{project_id}}/private-nat-gateways/{{resource_id}}/tags/{{key}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key
    required    string    path    Specifies the tag key.
  --resource_id
    required    string    path    Specifies the ID of the private NAT gateway.
```

## Examples

```bash
hcloud NAT DeletePrivateNatTag --cli-profile=profileName --project_id=value --key=value --resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 204) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 204)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
