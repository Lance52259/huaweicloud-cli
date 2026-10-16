# UpdateGroupGeneralPolicy

This API is used to update the basic settings of a repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/groups/{{group_id}}/general-policy`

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

1. Run `hcloud CodeArtsRepo UpdateGroupGeneralPolicy/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateGroupGeneralPolicy/v4 --skeleton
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
    "group_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo UpdateGroupGeneralPolicy/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
