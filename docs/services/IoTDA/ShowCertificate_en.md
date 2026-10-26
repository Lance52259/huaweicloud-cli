# ShowCertificate

This API is used by an application to query a CA certificate on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/certificates/{{certificate_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ShowCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ShowCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "certificate_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ShowCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  certificate_id
    string    Unique CA certificate ID, allocated by the platform when the certificate is uploaded.
  name
    string    Certificate name.
  cn_name
    string    CN of the CA certificate.
  owner
    string    Owner of the CA certificate.
  status
    boolean    Verification status of the CA certificate. **true** indicates that the certificate has been verified and can be used for device access authentication. **false** indicates that the certificate does not pass the verification.
  verify_code
    string    Verification code of the CA certificate.
  provision_enable
    boolean    Whether to enable the self-registration capability. The options are **true** (yes) and **false** (no). If this parameter is set to **true**, this function must be used together with the pre-provisioning function.
  template_id
    string    ID of the bound pre-provisioning template.
  ocsp_enable
    boolean    Whether to enable OCSP verification for device certificates issued by the CA certificate. Options: **true** (enabled) and **false** (disabled). If this parameter is set to **true** and the device certificate information contains the OCSP URL, the platform verifies the certificate status. If the certificate status is **revoked**, the platform rejects the device connection.
  ocsp_server_ca_id
    string    ID of the CA certificate on the OCSP server. This parameter is mandatory only when SSL is enabled on the OCSP server. The platform uses the CA certificate to authenticate the OCSP server.
  ocsp_ssl_enable
    boolean    Whether SSL encryption is enabled on the OCSP server. If SSL encryption is enabled, the CA certificate of the OCSP server must be configured.
  create_date
    string    Time when the certificate was created. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  effective_date
    string    Time when the CA certificate starts to take effect. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  expiry_date
    string    Time when CA certificate expires. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  content
    string    CA certificate content.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificate_id": "6d6d84ad4aad40e7a880848cfd229037",
  "cn_name": "localhost",
  "content": "-----BEGIN CERTIFICATE-----\nMIID8zCCAtugAwIBAgIJAPV0e5iC5R5iMA0GCSqGSIb3DQEBCwUAMIGPMQswCQYD\nVQQGEwJDSDERMA8GA1UECAwIU2hlbnpoZW4xETAPBgNVBAcMCFNoZW56aGVuMRMw\nEQYDVQQKDApIdWF3ZWlUZXN0MQwwCgYDVQQLDANJb1QxEzARBgNVBAMMClN0ZXZl\nbnplbmcxIjAgBgkqhkiG9w0BCQEWE3N0ZXZlbnplbmdAdGVzdC5jb20wHhcNMjAx\nMDIyMDM1ODIwWhcNMjMwODEyMDM1ODIwWjCBjzELMAkGA1UEBhMCQ0gxETAPBgNV\nBAgMCFNoZW56aGVuMREwDwYDVQQHDAhTaGVuemhlbjETMBEGA1UECgwKSHVhd2Vp\nVGVzdDEMMAoGA1UECwwDSW9UMRMwEQYDVQQDDApTdGV2ZW56ZW5nMSIwIAYJKoZI\nhvcNAQkBFhNzdGV2ZW56ZW5nQHRlc3QuY29tMIIBIjANBgkqhkiG9w0BAQEFAAOC\nAQ8AMIIBCgKCAQEAsatA78nO8L5eRZCnEryBe/ZMhxj/DFTuR6py1h7fTctQl3Bb\nB0AM2v5bd4wTAjtRqyA77F4+VswtuTJNNXJsO4RhRqHifx0rizFQZWkWIIMxs2eF\nCuNMovwehTn963bjcbMhKnhVjlXZzs5TtLaT8kovTofyNlxj7kwN1kD8YSc7cSpT\n2RwDHoiN5Yilalnm01eL2QHZxKySa2YlI1dUXe02KS3+6itSpOGM6p+4phf4Jlwb\n7TgY+ZjuM9qf20p4O5LyUnVjTCnb74tjGZeqIqJdYVIkW4al3IVHIzpxgVQq216g\nXT8srSiT2ewxrH4/mrf6AC8lVGjPuwTvx9GIGwIDAQABo1AwTjAdBgNVHQ4EFgQU\niTcay1Vw7AZMEKAooPaXqxRB2CUwHwYDVR0jBBgwFoAUiTcay1Vw7AZMEKAooPaX\nqxRB2CUwDAYDVR0TBAUwAwEB/zANBgkqhkiG9w0BAQsFAAOCAQEAHJFYdpRcDcSQ\n2AICoHDJW/xjOVmnHDxLmcN9Lx5CPUuFbzaIMm4ciW6NnfEKZKPvBn+ec8g+kp+J\np3a1f+uxpGlv0z/ykBezIGIF9yR3ajRM+pu3MqyCcpHajGJ6XkdWJOg5r+2gtF55\n9bhvImXhEYpWPm/GQHRTCHznxPYym6JGXOe4b+SwHx6t0dTwJpSzpKPwd8UAkuT3\nEu0slmvB16djfDUS3gcSc3e3EVEh7Fu8zQjxQWkQWDSVKTPCP0GOFIB5MOFSIt9V\n1sor7Q+c1+Ik7nyK3OEUFU85pEwbNsNu6IVuBNGP4ox2YjsyTQvZ+d5BancErQVg\nQIaGBzOr6w==\n-----END CERTIFICATE-----",
  "create_date": "20191212T121212Z",
  "effective_date": "20191212T121212Z",
  "expiry_date": "20221212T121212Z",
  "name": "test",
  "ocsp_enable": "false,",
  "ocsp_server_ca_id": "60fa667369d4840337930aec",
  "ocsp_ssl_enable": true,
  "owner": "CN=Huawei Cloud Core Network Product CA, O=Huawei, C=CN",
  "provision_enable": true,
  "state": true,
  "template_id": "61c970ce2d63eb6ee655dbf0",
  "verify_code": "bf0fcbfe-0026-4fdc-984d-53a1649bfaa8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
