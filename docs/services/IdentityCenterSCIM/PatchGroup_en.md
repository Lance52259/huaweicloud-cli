# PatchGroup

This API is used to update some attributes of an existing group and manage users in the group.

- Service: IdentityCenterSCIM (IdentityCenterSCIM)
- API Version: v1
- Request: `PATCH /{{tenant_id}}/scim/v2/Groups/{{group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Globally unique ID of a group
  --tenant_id
    required    string    path    Globally unique ID of a tenant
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

Run `hcloud IdentityCenterSCIM PatchGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterSCIM PatchGroup --skeleton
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
    "group_id": "value",
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenterSCIM PatchGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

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
