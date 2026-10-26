# PatchUser

This API is used to update some attributes of a user.

- Service: IdentityCenterSCIM (IdentityCenterSCIM)
- API Version: v1
- Request: `PATCH /{{tenant_id}}/scim/v2/Users/{{user_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --tenant_id
    required    string    path    Globally unique ID of a tenant
  --user_id
    required    string    path    Globally unique ID of a user
  --Operations.[N].op
    required    string    body    Update type. add: add an attribute; replace: replace an attribute; remove: remove an attribute.
  --schemas.[N]
    required    array<string>    body    Summary
  --Operations.[N].path
    optional    string    body    Attribute path to be updated.
  --Operations.[N].value
    optional    object    body    Attribute value. You do not need to set this parameter if you intend to remove an attribute.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenterSCIM PatchUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterSCIM PatchUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "Operations": [
      {
        "op": "value",
        "path": "value",
        "value": "value"
      }
    ],
    "schemas": [
      {}
    ]
  },
  "path": {
    "tenant_id": "value",
    "user_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenterSCIM PatchUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "active": false,
  "addresses": [
    {
      "country": "xxx",
      "formatted": "xxx",
      "locality": "xxx",
      "postalCode": "123456",
      "primary": true,
      "region": "xxx",
      "streetAddress": "xxx",
      "type": "work"
    }
  ],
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
  "locale": "en-US",
  "meta": {
    "created": "2023-04-08T14:53:43Z",
    "lastModified": "2023-04-16T21:32:55Z",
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
  "nickName": "xxx",
  "phoneNumbers": [
    {
      "primary": true,
      "type": "work",
      "value": "xxx"
    }
  ],
  "preferredLanguage": "en-US",
  "schemas": [
    "urn:ietf:params:scim:schemas:core:2.0:User"
  ],
  "timezone": "xxx",
  "title": "xxx",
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
