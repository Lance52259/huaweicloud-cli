# ListGroups

This API is used to list groups. A maximum of 50 results can be returned for each request.

- Service: IdentityCenterSCIM (IdentityCenterSCIM)
- API Version: v1
- Request: `GET /{{tenant_id}}/scim/v2/Groups`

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
hcloud IdentityCenterSCIM ListGroups --cli-profile=profileName --tenant_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "Resources": [
    {
      "displayName": "SCIM group name g1",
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
  ],
  "itemsPerPage": 10,
  "schemas": [
    "urn:ietf:params:scim:api:messages:2.0:ListResponse"
  ],
  "startIndex": "649040aaaaaaaaaaaa3e3050",
  "totalResults": 1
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
