# CreateGroup

This API is used to synchronize a group to IAM Identity Center using the SCIM protocol.

- Service: IdentityCenterSCIM (IdentityCenterSCIM)
- API Version: v1
- Request: `POST /{{tenant_id}}/scim/v2/Groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --tenant_id
    required    string    path    Globally unique ID of a tenant
  --displayName
    required    string    body    Display name of a group
  --schemas.[N]
    required    array<string>    body    Summary
  --externalId
    optional    string    body    External ID
  --members.[N].$ref
    optional    string    body    Reference information of a member
  --members.[N].type
    optional    string    body    Member type. User: user
  --members.[N].value
    optional    string    body    Globally unique ID of a member
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenterSCIM CreateGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterSCIM CreateGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "displayName": "value",
    "externalId": "value",
    "members": [
      {
        "$ref": "value",
        "type": "value",
        "value": "value"
      }
    ],
    "schemas": [
      {}
    ]
  },
  "path": {
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenterSCIM CreateGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "ddisplayName": "SCIM group name g1",
  "id": "0efaa0db-6aa4-7aaa-6aa5-c222aaaaf31a",
  "members": [
    {
      "$ref": "../Users/ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9",
      "type": "User",
      "value": "ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9"
    }
  ],
  "meta": {
    "created": "2023-04-08T14:53:43Z",
    "lastModified": "2023-04-08T14:53:43Z",
    "resourceType": "Group"
  },
  "schemas": [
    "urn:ietf:params:scim:schemas:core:2.0:Group"
  ]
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
