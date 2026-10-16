# UploadCerts

This interface is used for uploading certificate files.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/certs/upload`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Specify the cluster ID to be operated on.
  --bucket_name
    required    string    body    The OBS bucket where the certificate file is stored (the bucket type must be either standard storage or infrequent access storage; archive storage is not supported).
  --certs_object
    required    string    body    Certificate file object. The size of the certificate file must not exceed 1MB. The certificate name must be between 4 and 32 characters, starting with a letter and ending with one of the following extensions: (.cer|.crt|.rsa|.jks|.pem|.p10|.pfx|.p12|.csr|.der|.keystore). It can include letters, numbers, hyphens, underscores, or periods, but must not contain any other special characters.
```

## Examples

```bash
hcloud CSS UploadCerts/v1 --cli-profile=profileName --project_id=value --cluster_id=value --bucket_name=value --certs_object=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
