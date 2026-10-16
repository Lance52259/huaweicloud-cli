# ListEntitiesForPolicyV5

This API is used to query all entities attached to a specified identity policy.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/policies/{{policy_id}}/attached-entities`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --policy_id
    required    string    path    Identity policy ID. The value contains 1 to 64 characters, including only letters, digits, and hyphens (-).
  --entity_type
    optional    string    query    Entity type, which can be **user**, **group**, or **agency**.
  --limit
    optional    integer    query    Number of records displayed on each page. The value ranges from 1 to 200. The default value is 100.
  --marker
    optional    string    query    Pagination marker. The value contains 4 to 400 characters, including only letters, digits, and the following special characters: +/=-_
```

## Examples

1. Run `hcloud IAM ListEntitiesForPolicyV5/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM ListEntitiesForPolicyV5/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "policy_id": "value"
  },
  "query": {
    "entity_type": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud IAM ListEntitiesForPolicyV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 3,
    "next_marker": "marker"
  },
  "policy_agencies": [
    {
      "agency_id": "string",
      "attached_at": "2023-09-25T09:29:06.817Z"
    }
  ],
  "policy_groups": [
    {
      "attached_at": "2023-09-25T09:29:06.817Z",
      "group_id": "string"
    }
  ],
  "policy_users": [
    {
      "attached_at": "2023-09-25T09:29:06.817Z",
      "user_id": "string"
    }
  ]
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
