# UpdateProjectGeneralPolicy

This API is used to update basic project settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/projects/{{project_id}}/general-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateProjectGeneralPolicy/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateProjectGeneralPolicy/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "branch_name_regex": "string",
    "disable_fork": true,
    "generate_pre_merge_ref": true,
    "tag_name_regex": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateProjectGeneralPolicy/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  disable_fork
    boolean    **Definition**:
    Whether to disable fork.
  branch_name_regex
    string    **Definition**:
    Regular expression of the branch name
    **Value range**:
    1–1,000 characters.
  tag_name_regex
    string    **Definition**:
    Regular expression of the tag name
    **Value range**:
    1–1,000 characters.
  generate_pre_merge_ref
    boolean    **Definition**:
    Generate a merge request for pre-merging
```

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
