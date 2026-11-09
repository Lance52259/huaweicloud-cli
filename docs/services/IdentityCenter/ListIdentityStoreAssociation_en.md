# ListIdentityStoreAssociation

This API is used to obtain identity source configurations of an IAM Identity Center service instance. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/identity-store-associations`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
```

## Examples

```bash
hcloud IdentityCenter ListIdentityStoreAssociation --cli-profile=profileName --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  identity_store_associations.[N].identity_store_id
    string    Globally unique ID of the identity source associated with an IAM Identity Center instance.
  identity_store_associations.[N].identity_store_type
    string    Identity source type.
  identity_store_associations.[N].authentication_type
    string    Login authentication type.
  identity_store_associations.[N].provisioning_type.[N]
    array<string>    Provisioning type.
  identity_store_associations.[N].status
    string    Whether the identity source is enabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "identity_store_associations": [
    {
      "authentication_type": "SAML_2.0",
      "identity_store_id": "d-xxxxx",
      "identity_store_type": "UserPool",
      "provisioning_type": [
        "DEFAULT"
      ],
      "status": "ENABLED"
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
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
