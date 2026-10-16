# ConfirmPolicyAntileakageMap

This API is used to query details about sensitive information options.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/tag/antileakage/map`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --lang
    required    string    query    **Definition**
    Language
    **Constraints**
    N/A
    **Range**
    - cn: Chinese
    - en: English
    **Default Value**
    cn
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    **Default Value**
    0
```

## Examples

```bash
hcloud WAF ConfirmPolicyAntileakageMap --cli-profile=profileName --project_id=value --lang=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  leakagemap.sensitive.[N]
    array<string>    **Definition**
    Content type of sensitive information.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  leakagemap.code.[N]
    array<string>    **Definition**
    Return code of sensitive information.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.code
    string    **Definition**
    Response code interception, which is used to capture and process specific HTTP response codes.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.id_card
    string    **Definition**
    ID card number, which is the unique code for identifying an individual.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.sensitive
    string    **Definition**
    Sensitive information filtering, which is used to detect and process sensitive information.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.phone
    string    **Definition**
    Phone number, which is used for contact.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.responseCode
    string    **Definition**
    The various response codes involved in the options, for example, 400, 401, and 404.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.email
    string    **Definition**
    Email address, which is used for electronic communication.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "leakagemap": {
    "code": [
      "400",
      "401",
      "402",
      "403",
      "404",
      "405",
      "500",
      "501",
      "502",
      "503",
      "504",
      "507"
    ],
    "sensitive": [
      "id_card",
      "phone",
      "email"
    ]
  },
  "locale": {
    "code": "Response code interception",
    "email": "Email",
    "id_card": "ID card number",
    "phone": "Phone number",
    "responseCode": "404",
    "sensitive": "Sensitive information filtering"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
