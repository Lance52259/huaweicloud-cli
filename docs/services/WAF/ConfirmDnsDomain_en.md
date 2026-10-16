# ConfirmDnsDomain

This API is used to query the domain names hosted on DNS.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/dns-domain`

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
```

## Examples

```bash
hcloud WAF ConfirmDnsDomain --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  next_marker
    string    DNS ID.
  items.[N].id
    string    dns-id
  items.[N].domain
    string    Domain name.
  items.[N].servers.[N].type
    string    Type.
  items.[N].servers.[N].address
    string    Address.
  items.[N].protect_port
    string    Protected port.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "domain": "www.example-shop.com",
      "id": "dns-domain-001",
      "protect_port": "80,443",
      "servers": [
        {
          "address": "103.21.244.12",
          "type": "A"
        },
        {
          "address": "103.21.244.13",
          "type": "A"
        },
        {
          "address": "2408:871a:2000:1001::12",
          "type": "AAAA"
        }
      ]
    }
  ],
  "next_marker": "eyJtb2RhcmVyIjoiMjAyNC0wNi0wMV8xMDowMDowMCJ9"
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
