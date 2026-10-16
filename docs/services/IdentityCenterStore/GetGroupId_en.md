# GetGroupId

This API is used to query the group ID in exact match based on either the display name or the external identity source ID. They cannot be both specified. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `POST /v1/identity-stores/{{identity_store_id}}/groups/retrieve-group-id`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --alternate_identifier.external_id.id
    optional    string    body    Resource ID issued by an external identity provider.
  --alternate_identifier.external_id.issuer
    optional    string    body    Issuer of an external ID.
  --alternate_identifier.unique_attribute.attribute_path
    optional    string    body    Attribute path.
  --alternate_identifier.unique_attribute.attribute_value
    optional    string    body    Attribute value.
```

## Examples

1. Run `hcloud IdentityCenterStore GetGroupId --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore GetGroupId --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "alternate_identifier": {
      "external_id": {
        "id": "value",
        "issuer": "value"
      },
      "unique_attribute": {
        "attribute_path": "value",
        "attribute_value": "value"
      }
    }
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

```bash
hcloud IdentityCenterStore GetGroupId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
