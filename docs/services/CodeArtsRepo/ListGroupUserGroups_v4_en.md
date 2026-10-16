# ListGroupUserGroups

Query the member group list under an organization.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/user-groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --search
    optional    string    query    **Definition**:
    ID of a user group in an organization
    **Value range**:
    1–1,000 characters.
```

## Examples

1. Run `hcloud CodeArtsRepo ListGroupUserGroups/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListGroupUserGroups/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "group_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "search": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListGroupUserGroups/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "created_at": "2025-09-17T19:30:03.275+08:00",
    "description": null,
    "group_type": null,
    "id": 345,
    "member_count": 1,
    "name": "team1",
    "project_id": null,
    "tenant_id": "159b65b41ead484d8ddff250a4731781",
    "updated_at": "2025-09-17T19:30:03.275+08:00",
    "user_group_id": "2e191c60e5c04aa9a57a27344d4b74d4"
  },
  {
    "created_at": "2025-09-17T19:30:03.275+08:00",
    "description": null,
    "group_type": null,
    "id": 346,
    "member_count": 1,
    "name": "team2",
    "project_id": null,
    "tenant_id": "159b65b41ead484d8ddff250a4731781",
    "updated_at": "2025-09-17T19:30:03.275+08:00",
    "user_group_id": "2e191c60e5c04aa9a57a27344d4b74d4"
  }
]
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
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.004404",
  "error_msg": "Project Not Found. Project Not Found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
