# ServiceProviderConfig

This API is used to query the SCIM configuration in IAM Identity Center.

- Service: IdentityCenterSCIM (IdentityCenterSCIM)
- API Version: v1
- Request: `GET /{{tenant_id}}/scim/v2/ServiceProviderConfig`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --tenant_id
    required    string    path    Globally unique ID of a tenant
```

## Examples

```bash
hcloud IdentityCenterSCIM ServiceProviderConfig --cli-profile=profileName --tenant_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "authenticationSchemes": [
    {
      "description": "Authentication scheme using the AAA Authentication Standard",
      "documentationUri": null,
      "name": "Authentication Name",
      "primary": true,
      "specUri": "http://www.example.org/doc/auth1234",
      "type": "authenticationtype"
    }
  ],
  "bulk": {
    "maxOperations": null,
    "maxPayloadSize": null,
    "supported": false
  },
  "changePassword": {
    "supported": false
  },
  "documentationUri": null,
  "etag": {
    "supported": false
  },
  "filter": {
    "maxResults": null,
    "supported": false
  },
  "patch": {
    "supported": false
  },
  "schemas": [
    "urn:ietf:params:scim:schemas:core:2.0:ServiceProviderConfig"
  ],
  "sort": {
    "supported": false
  }
}
```
### Error response example (HTTP 400)

```json
{
  "detail": "string",
  "schema": "string",
  "schemas": [
    "string"
  ],
  "status": 0,
  "timeStamp": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "detail": "string",
  "schema": "string",
  "schemas": [
    "string"
  ],
  "status": 0,
  "timeStamp": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "detail": "string",
  "schema": "string",
  "schemas": [
    "string"
  ],
  "status": 0,
  "timeStamp": "string"
}
```
### Error response example (HTTP 409)

```json
{
  "detail": "string",
  "schema": "string",
  "schemas": [
    "string"
  ],
  "status": 0,
  "timeStamp": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "detail": "string",
  "schema": "string",
  "schemas": [
    "string"
  ],
  "status": 0,
  "timeStamp": "string"
}
```

## Common Error Codes

No built-in error code data for this service.
