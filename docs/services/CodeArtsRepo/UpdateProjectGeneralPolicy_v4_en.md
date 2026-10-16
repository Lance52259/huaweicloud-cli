# UpdateProjectGeneralPolicy

This API is used to update basic project settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/projects/{{project_id}}/general-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --branch_name_regex
    optional    string    body    **Definition**:
    Regular expression of the branch name
    **Value range**:
    1–1,000 characters.
  --disable_fork
    optional    boolean    body    **Definition**:
    Whether to disable fork.
  --generate_pre_merge_ref
    optional    boolean    body    **Definition**:
    Generate a merge request for pre-merging
  --tag_name_regex
    optional    string    body    **Definition**:
    Regular expression of the tag name
    **Value range**:
    1–1,000 characters.
```

## Examples

1. Run `hcloud CodeArtsRepo UpdateProjectGeneralPolicy/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateProjectGeneralPolicy/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "branch_name_regex": "value",
    "disable_fork": true,
    "generate_pre_merge_ref": true,
    "tag_name_regex": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsRepo UpdateProjectGeneralPolicy/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "branch_name_regex": null,
  "disable_fork": false,
  "generate_pre_merge_ref": false,
  "tag_name_regex": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
