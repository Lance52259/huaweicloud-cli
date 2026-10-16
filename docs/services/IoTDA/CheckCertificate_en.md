# CheckCertificate

This API is used by an application to verify a device CA certificate on the IoT platform to check whether the user has the private key of the CA certificate.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/certificates/{{certificate_id}}/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    Instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario.
  --Sp-Auth-Token
    optional    string    header    SP user token. Call the IoBPS service to obtain the SP user token.
  --Stage-Auth-Token
    optional    string    header    Stage user token, which is provided only for the IoT Stage service.
  --certificate_id
    required    string    path    Unique CA certificate ID, allocated by the platform when the certificate is uploaded.
  --action_id
    required    string    query    Operation performed on the certificate. Currently, only **verify** (certificate verification) is supported.
  --verify_content
    required    string    body    Certificate content to verify.
```

## Examples

1. Run `hcloud IoTDA CheckCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CheckCertificate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "verify_content": "value"
  },
  "path": {
    "certificate_id": "value",
    "project_id": "value"
  },
  "query": {
    "action_id": "value"
  }
}
```

```bash
hcloud IoTDA CheckCertificate --cli-profile=profileName --cli-jsonInput=request.json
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
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
