# ImportCertificate

Import a certificate to CCM.

- Service: SCM (SCM)
- API Version: v3
- Request: `POST /v3/scm/certificates/import`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SCM ImportCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SCM ImportCertificate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "certificate": "string",
    "certificate_chain": "string",
    "duplicate_check": true,
    "enc_certificate": "string",
    "enc_private_key": "string",
    "enterprise_project_id": "string",
    "name": "string",
    "private_key": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SCM ImportCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
