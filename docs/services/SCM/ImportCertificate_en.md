# ImportCertificate

Import a certificate to CCM.

- Service: SCM (SCM)
- API Version: v3
- Request: `POST /v3/scm/certificates/import`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --certificate
    required    string    body    Certificate content, which can be an intermediate certificate or a root certificate. If the certificate_chain field is transferred to the certificate chain, this field is set to the certificate. Use the escape character **\n** or **\r\n** to replace carriage return and line feed characters.
  --name
    required    string    body    Certificate name. Enter a string of 3 to 63 characters. Only letters, numbers, underscores (_), hyphens (-), and periods (.) are allowed.
  --private_key
    required    string    body    Private key of a certificate.
    The private key protected by password cannot be uploaded. The carriage return character must be replaced with the escape character **\n** or **\r\n**.
  --certificate_chain
    optional    string    body    Certificate chain, which is optional and can be transferred through the certificate field. Use the escape character **\n** or **\r\n** to replace carriage return and line feed characters.
  --duplicate_check
    optional    boolean    body    Whether the same certificate can be uploaded.
    - true: disagree
    - false: agree
  --enc_certificate
    optional    string    body    (Optional) The content of an SM encryption certificate Use the escape character **\n** or **\r\n** to replace carriage return and line feed characters.
  --enc_private_key
    optional    string    body    (Optional) Private key of an SM encryption certificate
    The private key protected by password cannot be uploaded. The carriage return character must be replaced with the escape character **\n** or **\r\n**.
  --enterprise_project_id
    optional    string    body    Enterprise project ID. If the enterprise project function is not enabled, you do not need to set this parameter. If the enterprise project function is enabled, you can set this parameter when querying a resource. If this parameter is not specified, the system searches for the required resource in all the enterprise projects that you have permissions for. In this case, the value of **enterprise_project_id** is **all**. The parameter value must meet one of the following requirements:
    - The value is **all**.
    - The value is **0**.
    - The value matches the **^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$** regular expression.
```

## Examples

1. Run `hcloud SCM ImportCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SCM ImportCertificate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "certificate": "value",
    "certificate_chain": "value",
    "duplicate_check": true,
    "enc_certificate": "value",
    "enc_private_key": "value",
    "enterprise_project_id": "value",
    "name": "value",
    "private_key": "value"
  }
}
```

```bash
hcloud SCM ImportCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  certificate_id
    string    Certificate ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "certificate_id": "scs1600313391074"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
