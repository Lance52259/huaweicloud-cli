# ShowGroup

This API is used to obtain repository group information.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/{{project_id}}/groups/{{group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CodeArtsRepo ShowGroup/v4 --cli-profile=profileName --project_id=value --group_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  creator_id
    integer    Creator ID
  project_id
    string    Project ID
  created_at
    string    Creation time
  description
    string    Description
  full_name
    string    Repository group full name
  ancestor_ids.[N]
    array<integer>    Repository group path ID
  ancestor_names.[N]
    array<string>    Repository group path name
  id
    integer    Repository group ID
  members_count
    integer    Number of repository group members
  name
    string    Repository group name
  repository_count
    integer    Number of repositories
  star_count
    integer    Followed count
  starred
    boolean    Follow or not
  subgroup_count
    integer    Number of sub-groups
  visibility
    string    Visibility. The value can be private or public
  sum.open_merge_requests_count
    integer    Number of MRs in the open status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ancestor_ids": [
    2111665683,
    2111665684,
    2111665685
  ],
  "ancestor_names": [
    "q",
    "1",
    "2"
  ],
  "creator_id": 9125,
  "description": "",
  "full_name": "1a92b5c48d914f11893ca983d01a1d33 / q / 1 / 2",
  "id": 2111665685,
  "members_count": 2,
  "name": "2",
  "project_id": "1a92b5c48d914f11893ca983d01a1d33",
  "repository_count": 1,
  "star_count": 0,
  "starred": false,
  "subgroup_count": 0,
  "sum": {
    "open_merge_requests_count": 0
  },
  "visibility": "private"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permission and try again."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.004404",
  "error_msg": "Group Not Found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
