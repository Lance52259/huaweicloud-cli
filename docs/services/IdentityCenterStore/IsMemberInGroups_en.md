# IsMemberInGroups

This API is used to query whether a user is a member of a group based on the user ID and group ID list. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `POST /v1/identity-stores/{{identity_store_id}}/is-member-in-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --group_ids.[N]
    required    array<string>    body    Group ID list.
  --member_id
    required    string    body    Group member ID.
  --member_id.user_id
    required    string    body    Globally unique ID of an IAM Identity Center user in the identity source.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenterStore IsMemberInGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore IsMemberInGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group_ids": [
      {}
    ],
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
hcloud IdentityCenterStore IsMemberInGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].group_id
    string    Globally unique ID of an IAM Identity Center group in the identity source.
  results.[N].member_id
    string    Group member ID.
  results.[N].member_id.user_id
    string    Globally unique ID of an IAM Identity Center user in the identity source.
  results.[N].membership_exists
    boolean    Boolean value, indicating whether a user is in a group.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "group_id": "0efaa0db-6aa4-7aaa-6aa5-c222aaaaf31a",
      "member_id": {
        "user_id": "ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9"
      },
      "membership_exists": true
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
