# ShowPolicyGeoipMap

This API is used to query the details about locations supported by a geolocation access control rule.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/tag/geoip/map`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --lang
    optional    string    query    **Definition**
    Language
    **Constraints**
    N/A
    **Range**
    - cn: Chinese
    - en: English
    **Default Value**
    cn
```

## Examples

```bash
hcloud WAF ShowPolicyGeoipMap --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  continent
    object    **Definition**
    Names of countries on each continent.
    **Range**
    N/A
  geomap
    object    **Definition**
    The key value indicates the abbreviation of each country. **AB** and **AB2** are excluded. **AB** indicates countries and regions outside the Chinese mainland. **AB2** indicates countries and regions outside China. If the key is **CN**, the array contains the abbreviations of provinces in China.
    **Range**
    N/A
  locale
    object    **Definition**
    **geomap** values displayed in corresponding languages.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "continent": {
    "south_america": [
      "Colombia"
    ]
  },
  "geomap": {
    "CN": [
      "BJ",
      "SH",
      "TJ"
    ]
  },
  "locale": {
    "Afghanistan": "Afghanistan",
    "Ahvenanmaa": "Ahvenanmaa"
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
