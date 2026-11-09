# ListProjectMergeRequestTemplates

This API is used to obtain the merge request template list of a project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/merge-requests/templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --template_name
    optional    string    query    **Definition**
    Name of the template to be searched for.
    **Range**
    1–100,000 characters.
```

## Examples

```bash
hcloud CodeArtsRepo ListProjectMergeRequestTemplates/v4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N]
    array<object>    Response body of the repository merge request template
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "auto_extract_mr_title": 0,
    "created_at": "2025-03-06T19:56:21+08:00",
    "creator": {
      "avatar_url": null,
      "email": "liujian@example.com",
      "id": 9124,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "dev",
      "state": "active",
      "tenant_name": "example_name",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c",
      "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "description": "description",
    "id": 2278,
    "is_default": true,
    "is_wip": true,
    "merge_request_title": "title",
    "project_id": "4f96a4f00f17466bab756a2379236c85",
    "template_name": "name",
    "updated_at": "2025-03-06T19:56:21+08:00"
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
