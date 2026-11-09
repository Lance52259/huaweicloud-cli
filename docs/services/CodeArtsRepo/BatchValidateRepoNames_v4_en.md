# BatchValidateRepoNames

This API is used to check repository names in batches.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repository-names/validations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    optional    integer    body    **Definition**:
    Repository group ID. If the repository name to be checked is in the project root directory, this parameter is not required.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    1-2147483647
  --name
    optional    string    body    **Definition**:
    Repository name
    **Constraints**:
    - Mandatory
    - Start with a letter, digit, or underscore (_), and use letters, digits, hyphens (-), underscores (_), and periods (.). Do not end with .git, .atom, or a period (.).
    - The repository path (including the repository group name and repository name) cannot exceed 256 characters.
    **Value range**:
    N/A
    **Default value**:
    N/A
  --project_id
    optional    string    body    **Definition**:
    Project ID
    **Constraints**:
    Mandatory
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

```bash
hcloud CodeArtsRepo BatchValidateRepoNames/v4 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N]
    array<object>    Check result
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "error_message": null,
    "group_id": null,
    "name": "ff123",
    "project_id": "7efec10fa1704f07aa118ea3d5a93413",
    "result": true
  },
  {
    "error_message": "Repository or repository group with the same name already exists.",
    "group_id": null,
    "name": "r1",
    "project_id": "7efec10fa1704f07aa118ea3d5a93413",
    "result": false
  },
  {
    "error_message": "Repository or repository group with the same name already exists.",
    "group_id": 2111926488,
    "name": "fff",
    "project_id": "7efec10fa1704f07aa118ea3d5a93413",
    "result": false
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
