# DownloadHttpSignCert

This API is used to download an HTTP signature certificate.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/notifications/certifications/download/{{certificate_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --certificate_id
    required    string    path    The certificate ID. It is in *SMN_{RegionID}_{UUID}.pem* format.
```

## Examples

```bash
hcloud SMN DownloadHttpSignCert --cli-profile=profileName --certificate_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
        Certificate file.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
