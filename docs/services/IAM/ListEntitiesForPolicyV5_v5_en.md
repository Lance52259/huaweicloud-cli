# ListEntitiesForPolicyV5

This API is used to query all entities attached to a specified identity policy.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/policies/{{policy_id}}/attached-entities`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM ListEntitiesForPolicyV5/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM ListEntitiesForPolicyV5/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM ListEntitiesForPolicyV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policy_agencies.[N].agency_id
    string    Agency or trust agency ID. The value contains 1 to 64 characters, including only letters, digits, and hyphens (-).
  policy_agencies.[N].attached_at
    string    Time when an identity policy is attached.
  policy_groups.[N].group_id
    string    Group ID. The value contains 1 to 64 characters, including only letters, digits, and hyphens (-).
  policy_groups.[N].attached_at
    string    Time when an identity policy is attached.
  policy_users.[N].user_id
    string    IAM user ID.
  policy_users.[N].attached_at
    string    Time when an identity policy is attached.
  page_info.next_marker
    string    If this parameter exists, there are subsequent items that are not displayed in the current response body. The value can be used as the pagination marker parameter for the next request to obtain information about the next page. This API can be repeatedly called until this field does not exist.
  page_info.current_count
    integer    Number of items returned on this page.
```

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
