# ShowProjectGeneralPolicy

This API is used to obtain basic settings of a specified project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/policies/general`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CodeArtsRepo ShowProjectGeneralPolicy/v4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  disable_fork
    boolean    **Definition**
    Whether to disable fork.
  forbidden_developer_create_branch
    boolean    **Definition**
    Whether to forbid developers to create branches.
  forbidden_developer_create_tag
    boolean    **Definition**
    Whether to forbid developers to create tags.
  forbidden_committer_create_branch
    boolean    **Definition**
    Developers are not allowed to create tags.
  branch_name_regex
    string    **Definition**
    Regular expression of the branch name.
    **Range**
    1–1,000 characters.
  tag_name_regex
    string    **Definition**
    Regular expression of the tag name.
    **Range**
    1–1,000 characters.
  generate_pre_merge_ref
    boolean    **Definition**
    Generate a merge request for pre-merging.
  forbidden_gitlab_access
    boolean    **Definition**
    Whether to forbid repo access.
  rebase_disable_trigger_webhook
    boolean    **Definition**
    Whether to forbid the MR rebase to trigger the webhook event.
  open_gpg_verified
    boolean    **Definition**
    Whether to enable GPG public key authentication.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "branch_name_regex": null,
  "disable_fork": false,
  "forbidden_committer_create_branch": null,
  "forbidden_developer_create_branch": false,
  "forbidden_developer_create_tag": false,
  "forbidden_gitlab_access": null,
  "generate_pre_merge_ref": false,
  "open_gpg_verified": null,
  "rebase_disable_trigger_webhook": null,
  "tag_name_regex": null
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
