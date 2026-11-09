# GetGroupId

This API is used to query the group ID in exact match based on either the display name or the external identity source ID. They cannot be both specified. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `POST /v1/identity-stores/{{identity_store_id}}/groups/retrieve-group-id`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --alternate_identifier
    required    string    body    Alternative identifier.
  --alternate_identifier.external_id
    optional    string    body    Resource ID issued by an external identity provider.
  --alternate_identifier.external_id.id
    optional    string    body    Resource ID issued by an external identity provider.
  --alternate_identifier.external_id.issuer
    optional    string    body    Issuer of an external ID.
  --alternate_identifier.unique_attribute
    optional    string    body    Unique attribute of a specific principal.
  --alternate_identifier.unique_attribute.attribute_path
    optional    string    body    Attribute path.
  --alternate_identifier.unique_attribute.attribute_value
    optional    string    body    Attribute value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenterStore GetGroupId --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore GetGroupId --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alternate_identifier": {
      "external_id": {
        "id": "string",
        "issuer": "string"
      },
      "unique_attribute": {
        "attribute_path": "string",
        "attribute_value": "string"
      }
    }
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenterStore GetGroupId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group_id
    string    Globally unique ID of an IAM Identity Center group in the identity source.
  identity_store_id
    string    Globally unique ID of an identity source.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_id": "0efaa0db-6aa4-7aaa-6aa5-c222aaaaf31a",
  "identity_store_id": "d-a00aaaa33f"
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
