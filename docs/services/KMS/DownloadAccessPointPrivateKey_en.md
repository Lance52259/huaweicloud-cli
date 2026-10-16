# DownloadAccessPointPrivateKey

This API is used to download an custom access point private key

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/access-points/{{access_point_id}}/get-privatekey`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --access_point_id
    required    string    path    **Definition**
    Access point ID
    **Constraints**
    N/A
    **Range**
    The value must be in UUID format consisting of 36 characters.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud KMS DownloadAccessPointPrivateKey --cli-profile=profileName --project_id=value --access_point_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  access_point_id
    string    **Definition**
    Access point ID
    **Range**
    N/A
  private_key
    string    **Definition**
    Private key of a general access point
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_point_id": "848dfd78-aa36-482a-96b9-405f70619ffd",
  "private_key": "2026-06-03T03:20:01Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
