# UpdatePrimaryRegion

Update the primary region to which the key belongs. After the changing, the current region becomes a replica region.

- Service: KMS (KMS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/kms/keys/{{key_id}}/update-primary-region`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_id
    required    string    path    ID of the key to be updated. 36 bytes, meeting the regular expression matching requirement “^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”
    Example：0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --key_id
    required    string    body    ID of the key to be updated. 36 bytes, meeting the regular expression matching requirement “^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”
    Example：0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --primary_region
    required    string    body    Specifies the region code of the new primary region to which the key belongs. Example: cn-north-4
```

## Examples

```bash
hcloud KMS UpdatePrimaryRegion --cli-profile=profileName --project_id=value --key_id=value --key_id=value --primary_region=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    ID of the key. 36 bytes, meeting the regular expression matching requirement “^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”
    Example：0d0466b0-e727-4d9c-b35d-f84bb474a37f
  primary_region
    string    Code of the primary region where the key belongs. Example: cn-north-4
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
  "primary_region": "cn-north-4"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
