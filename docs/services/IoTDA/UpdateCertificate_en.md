# UpdateCertificate

This API is used by an application to update a CA certificate on the IoT platform. This API is supported only by standard and enterprise editions.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `PUT /v5/iot/{{project_id}}/certificates/{{certificate_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    Instance ID. Unique identifier of each instance in the physical multi-tenant scenario. Mandatory for professional editions and recommended in other cases. Log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID. For details, see [[Viewing Instance Details](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0121.html)](tag:hws_hk).
  --Sp-Auth-Token
    optional    string    header    SP user token. Call the IoBPS service to obtain the SP user token.
  --certificate_id
    required    string    path    Unique CA certificate ID, allocated by the platform when the certificate is uploaded.
  --ocsp_enable
    optional    boolean    body    Whether to enable OCSP validation for device certificates under this CA certificate. When set to true and the device certificate information includes an OCSP URL, the platform will verify the certificate status. If the certificate status is revoked, the platform will reject the device connection. true: Enable, false: Disable.
  --ocsp_server_ca_id
    optional    string    body    The OCSP server-side CA certificate ID must be configured when the OCSP server uses the HTTPS protocol; otherwise, authentication will fail.
  --ocsp_ssl_enable
    optional    boolean    body    Whether SSL is enabled for accessing the OCSP server, and if enabled, the server's CA certificate verification must be configured.
  --provision_enable
    optional    boolean    body    Whether to enable the self-registration capability. The options are **true** (yes) and **false** (no). If this parameter is set to **true**, this function must be used together with the pre-provisioning function.
  --template_id
    optional    string    body    ID of the pre-provisioning template bound to the CA certificate. If this parameter is set to **null**, the binding relationship is canceled.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA UpdateCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA UpdateCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ocsp_enable": true,
    "ocsp_server_ca_id": "b8bcc4e2f8594d2ba59c7fc28ef8d547",
    "ocsp_ssl_enable": true,
    "provision_enable": true,
    "template_id": "61c970ce2d63eb6ee655dbf0"
  },
  "path": {
    "certificate_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA UpdateCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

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
