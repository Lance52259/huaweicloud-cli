# ShowDiffCommit

This API is used to query submission difference information based on commit id.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v2/projects/{{repo_id}}/repository/commits/{{sha}}/diff`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repo_id
    required    integer    path    Warehouse Short ID
  --sha
    required    string    path    Commit ID, which is the branch name or tag name of the repository.
```

## Examples

```bash
hcloud CodeArtsRepo ShowDiffCommit/v3 --cli-profile=profileName --repo_id=1 --sha=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.[N].old_path
    string    File Path Before Change
  result.[N].new_path
    string    File Path After Change
  result.[N].a_mode
    string    File Mode Before Change
  result.[N].b_mode
    string    File Mode After Change
  result.[N].new_file
    boolean    Whether a file is added for this change
  result.[N].renamed_file
    boolean    Do you want to rename the file?
  result.[N].deleted_file
    boolean    Indicates whether to delete files during the change.
  result.[N].diff
    string    Difference Information
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "a_mode": "100644",
      "b_mode": "100644",
      "deleted_file": false,
      "diff": "@@ -1,4 +1,7 @@\n y_mr_0721\n+\n+! [CloudIDE run successfully] (./image/screenshot.PNG)\n+\n edwwd\n # css \n **hhrh**",
      "new_file": false,
      "new_path": "README.md",
      "old_path": "README.md",
      "renamed_file": false
    }
  ],
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
