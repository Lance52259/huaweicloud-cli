# ShowValueList

This API is used to query a reference table.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/valuelist/{{valuelistid}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --valuelistid
    required    string    path    **Definition**
    Reference table ID. It can be obtained by calling the ListValueList API.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    You can obtain the ID by calling the **ListEnterpriseProject** API of EPS. To query resources associated with all enterprise projects in the current account, specify parameter **all_granted_eps**.
```

## Examples

```bash
hcloud WAF ShowValueList --cli-profile=profileName --project_id=value --valuelistid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the reference table
  name
    string    Reference table name.
  type
    string    **Definition**
    Reference table type.
    **Constraints**
    N/A
    **Range**
     - **url**
     - **params**
     - **ip**
     - **cookie**
     - **referer**
     - **user-agent**
     - **header**
     - **response_code**
     - **response_header**
     - **response_body**
    **Default Value**
    N/A
  description
    string    Reference table description
  values.[N]
    array<string>    Value of the reference table
  producer
    integer    Source of the reference table. 
     - **1**: The reference table was created by you.
     - **2**: The reference table was created by the intelligent access control protection.
  timestamp
    integer    Timestamp the rule is created. The value is a 13-digit timestamp in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "demo",
  "id": "63b1d9edf2594743bc7c6ee98527306c",
  "name": "RPmvp0m4",
  "producer": 1,
  "type": "response_code",
  "values": [
    "500"
  ]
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
