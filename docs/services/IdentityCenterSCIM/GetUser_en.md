# GetUser

This API is used to query user details.

- Service: IdentityCenterSCIM (IdentityCenterSCIM)
- API Version: v1
- Request: `GET /{{tenant_id}}/scim/v2/Users/{{user_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --tenant_id
    required    string    path    Globally unique ID of a tenant
  --user_id
    required    string    path    Globally unique ID of a user
```

## Examples

```bash
hcloud IdentityCenterSCIM GetUser --cli-profile=profileName --tenant_id=value --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "active": true,
  "displayName": "xxx",
  "emails": [
    {
      "primary": true,
      "type": "work",
      "value": "xxx"
    }
  ],
  "externalId": "123456",
  "id": "ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9",
  "meta": {
    "created": "2023-04-08T14:53:43Z",
    "lastModified": "2023-04-08T14:53:43Z",
    "resourceType": "User"
  },
  "name": {
    "familyName": "xxx",
    "formatted": "xxx",
    "givenName": "xxx",
    "honorificPrefix": "xxx",
    "honorificSuffix": "xxx",
    "middleName": "xxx"
  },
  "schemas": [
    "urn:ietf:params:scim:schemas:core:2.0:User"
  ],
  "userName": "xxx",
  "userType": "xxx"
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
