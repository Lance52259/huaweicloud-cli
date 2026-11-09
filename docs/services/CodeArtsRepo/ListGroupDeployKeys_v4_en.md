# ListGroupDeployKeys

This API is used to obtain the deployment key list of a repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/deploy-keys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
```

## Examples

```bash
hcloud CodeArtsRepo ListGroupDeployKeys/v4 --cli-profile=profileName --group_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition:**
    Deployment key ID.
  [N].title
    string    **Definition:**
    Deployment key title.
  [N].fingerprint
    string    **Definition:**
    Deployment key fingerprint.
  [N].created_at
    string    **Definition:**
    Creation time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "created_at": "2025-06-14T20:30:10+08:00",
    "fingerprint": "16:e4:e2:16:6d:38:dd:29:8e:48:6b:07:09:cf:37:fd",
    "id": 1,
    "title": "demo"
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
