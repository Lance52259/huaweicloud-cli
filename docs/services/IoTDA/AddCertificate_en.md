# AddCertificate

This API is used by an application to upload a device CA certificate to the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/certificates`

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
  --content
    required    string    body    Certificate content.
  --app_id
    optional    string    body    Resource space ID. This parameter is optional. If you have multiple resource spaces, you can use this parameter to specify the resource space to which the certificate to create will belong. If this parameter is not specified, the certificate to create will belong to the [default resource space](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0006.html#section0).
```

## Examples

1. Run `hcloud IoTDA AddCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA AddCertificate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_id": "value",
    "content": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA AddCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  certificate_id
    string    Unique CA certificate ID, allocated by the platform when the certificate is uploaded.
  cn_name
    string    CN of the CA certificate.
  owner
    string    Owner of the CA certificate.
  status
    boolean    Verification status of the CA certificate. **true** indicates that the certificate has been verified and can be used for device access authentication. **false** indicates that the certificate does not pass the verification.
  verify_code
    string    Verification code of the CA certificate.
  provision_enable
    boolean    Indicates whether to enable the provisioning-templates capability. The value true indicates that the function must be used with the provisioning-templates. **true** enable provisioning-templates, **false** disable provisioning-templates.
  template_id
    string    The id of provisioning-templates associated with the CA certificate.
  ocsp_enable
    boolean    Whether to enable OCSP validation for device certificates under this CA certificate. When set to true and the device certificate information includes an OCSP URL, the platform will verify the certificate status. If the certificate status is revoked, the platform will reject the device connection. true: Enable, false: Disable.
  ocsp_server_ca_id
    string    OCSP server-side CA certificate ID, configured only when SSL is enabled on the OCSP server. The platform uses this CA certificate to authenticate the OCSP server.
  ocsp_ssl_enable
    boolean    Whether the OCSP server has SSL encryption enabled, and if enabled, the OCSP server CA certificate must be configured.
  create_date
    string    Time when the certificate was created. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  effective_date
    string    Time when the CA certificate starts to take effect. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  expiry_date
    string    Time when CA certificate expires. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "certificate_id": "string",
  "cn_name": "string",
  "create_date": "20191212T121212Z",
  "effective_date": "20191212T121212Z",
  "expiry_date": "20221212T121212Z",
  "owner": "string",
  "provision_enable": true,
  "status": true,
  "template_id": "61c970ce2d63eb6ee655dbf0",
  "verify_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
