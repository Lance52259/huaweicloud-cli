# GetGroupMembershipId

This API is used to query the group membership ID based on the user ID and group ID. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `POST /v1/identity-stores/{{identity_store_id}}/group-memberships/retrieve-group-membership-id`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --group_id
    required    string    body    Globally unique ID of an IAM Identity Center group in the identity source.
  --member_id
    required    string    body    Group member ID.
  --member_id.user_id
    required    string    body    Globally unique ID of an IAM Identity Center user in the identity source.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenterStore GetGroupMembershipId --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore GetGroupMembershipId --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group_id": "string",
    "member_id": {
      "user_id": "string"
    }
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenterStore GetGroupMembershipId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  identity_store_id
    string    Globally unique ID of an identity source.
  membership_id
    string    Globally unique ID of a group membership in the identity source.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "identity_store_id": "d-a00aaaa33f",
  "membership_id": "2b0aa970-7aa4-3aaf-0aae-7a2eaaaae3a5"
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
