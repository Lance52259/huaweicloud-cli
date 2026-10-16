# CreateGroup

This API is used to synchronize a group to IAM Identity Center using the SCIM protocol.

- Service: IdentityCenterSCIM (IdentityCenterSCIM)
- API Version: v1
- Request: `POST /{{tenant_id}}/scim/v2/Groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud IdentityCenterSCIM CreateGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterSCIM CreateGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud IdentityCenterSCIM CreateGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
