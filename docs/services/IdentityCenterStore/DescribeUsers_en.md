# DescribeUsers

This API is used to query details about specified users in batches. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `POST /v1/identity-stores/{{identity_store_id}}/users/batch-query`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --user_ids.[N]
    required    array<string>    body    List of unique user IDs.
```

## Examples

1. Run `hcloud IdentityCenterStore DescribeUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore DescribeUsers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "user_ids": [
      {}
    ]
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

```bash
hcloud IdentityCenterStore DescribeUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "users": [
    {
      "addresses": [
        {
          "country": "country",
          "formatted": "formatted",
          "locality": "locality",
          "postal_code": "postalCode",
          "primary": false,
          "region": "region",
          "street_address": "streetAddress",
          "type": "work"
        }
      ],
      "created_at": 1753794283870,
      "created_by": "SCIM/87905e14-e3ab-43dd-8a48-xxxx",
      "display_name": "displayNamexxx",
      "email_verified": false,
      "emails": [
        {
          "primary": true,
          "type": "work",
          "value": "xx@xx.com",
          "verification_status": "NOT_VERIFIED"
        }
      ],
      "enabled": true,
      "enterprise": {
        "department": "department",
        "employee_number": "employeeNumber"
      },
      "external_id": "nickName",
      "external_ids": [
        {
          "id": "nickName"
        }
      ],
      "identity_store_id": "d-a23adaabca",
      "name": {
        "family_name": "familyNamedhf",
        "formatted": "givenNameupdategfgdhf familyNamedhf",
        "given_name": "givenNameupdategfgdhf"
      },
      "phone_numbers": [
        {
          "primary": true,
          "type": "work",
          "value": "100845277237"
        }
      ],
      "title": "title",
      "updated_at": 1753794283878,
      "updated_by": "SCIM/87905e14-e3ab-43dd-8a48-xxx",
      "user_id": "c59a3e4f-2cb2-4649-9874-38xxxx",
      "user_name": "your name"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
