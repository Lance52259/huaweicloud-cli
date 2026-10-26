# PutUser

This API is used to update a user.

- Service: IdentityCenterSCIM (IdentityCenterSCIM)
- API Version: v1
- Request: `PUT /{{tenant_id}}/scim/v2/Users/{{user_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --tenant_id
    required    string    path    Globally unique ID of a tenant
  --user_id
    required    string    path    Globally unique ID of a user
  --displayName
    required    string    body    Display name of a user
  --emails.[N].primary
    required    boolean    body    Whether the value is the user's primary email address
  --emails.[N].type
    required    string    body    Email address type
  --emails.[N].value
    required    string    body    Email address
  --name.familyName
    required    string    body    Family name of a user
  --name.givenName
    required    string    body    Given name of a user
  --schemas.[N]
    required    array<string>    body    Summary
  --userName
    required    string    body    Username, which uniquely identifies a user
  --active
    optional    boolean    body    Whether a user is enabled
  --addresses.[N].country
    optional    string    body    Country or region
  --addresses.[N].formatted
    optional    string    body    Formatted address to be displayed
  --addresses.[N].locality
    optional    string    body    Location
  --addresses.[N].postalCode
    optional    string    body    Postal code
  --addresses.[N].primary
    optional    boolean    body    Whether the address is the user's primary address
  --addresses.[N].region
    optional    string    body    Region
  --addresses.[N].streetAddress
    optional    string    body    Street
  --addresses.[N].type
    optional    string    body    Address type
  --externalId
    optional    string    body    External ID
  --id
    optional    string    body    Globally unique ID of a user
  --locale
    optional    string    body    Geographical area or location of a user
  --name.formatted
    optional    string    body    Formatted name to be displayed
  --name.honorificPrefix
    optional    string    body    Prefix of a user name
  --name.honorificSuffix
    optional    string    body    Suffix of a user name
  --name.middleName
    optional    string    body    Middle name of a user
  --nickName
    optional    string    body    Nickname of a user
  --phoneNumbers.[N].primary
    optional    boolean    body    Whether the value is the user's primary phone number
  --phoneNumbers.[N].type
    optional    string    body    Phone number type
  --phoneNumbers.[N].value
    optional    string    body    Phone number
  --preferredLanguage
    optional    string    body    User's preferred language
  --profileUrl
    optional    string    body    URL associated with a user
  --timezone
    optional    string    body    Time zone of a user
  --title
    optional    string    body    User title
  --urn:ietf:params:scim:schemas:extension:enterprise:2.0:User.costCenter
    optional    string    body    Cost center
  --urn:ietf:params:scim:schemas:extension:enterprise:2.0:User.department
    optional    string    body    Department
  --urn:ietf:params:scim:schemas:extension:enterprise:2.0:User.division
    optional    string    body    Division
  --urn:ietf:params:scim:schemas:extension:enterprise:2.0:User.employeeNumber
    optional    string    body    Employee ID
  --urn:ietf:params:scim:schemas:extension:enterprise:2.0:User.manager.value
    optional    string    body    Manager
  --urn:ietf:params:scim:schemas:extension:enterprise:2.0:User.organization
    optional    string    body    Organization
  --userType
    optional    string    body    User type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenterSCIM PutUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterSCIM PutUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "active": true,
    "addresses": [
      {
        "country": "value",
        "formatted": "value",
        "locality": "value",
        "postalCode": "value",
        "primary": true,
        "region": "value",
        "streetAddress": "value",
        "type": "value"
      }
    ],
    "displayName": "value",
    "emails": [
      {
        "primary": true,
        "type": "value",
        "value": "value"
      }
    ],
    "externalId": "value",
    "id": "value",
    "locale": "value",
    "name": {
      "familyName": "value",
      "formatted": "value",
      "givenName": "value",
      "honorificPrefix": "value",
      "honorificSuffix": "value",
      "middleName": "value"
    },
    "nickName": "value",
    "phoneNumbers": [
      {
        "primary": true,
        "type": "value",
        "value": "value"
      }
    ],
    "preferredLanguage": "value",
    "profileUrl": "value",
    "schemas": [
      {}
    ],
    "timezone": "value",
    "title": "value",
    "urn:ietf:params:scim:schemas:extension:enterprise:2": {
      "0:User": {
        "costCenter": "value",
        "department": "value",
        "division": "value",
        "employeeNumber": "value",
        "manager": {
          "value": "value"
        },
        "organization": "value"
      }
    },
    "userName": "value",
    "userType": "value"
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
hcloud IdentityCenterSCIM PutUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "active": true,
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
