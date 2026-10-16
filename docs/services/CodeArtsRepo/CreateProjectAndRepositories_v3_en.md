# CreateProjectAndRepositories

After a project is created, the parameters for creating a warehouse group are generated in the background. The parameters include the warehouse name, template ID, whether to import project members, and home project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `POST /v2/projects/repositories`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_name
    required    string    body    Project name. The options are as follows: The value can contain uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_), and must start with a letter.
  --repo_name
    required    string    body    Repository name. The options are as follows: The value can contain uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_), and must start with a letter.
  --external_project_info.external_key_message
    optional    string    body    Key Information Stored by a Third Party in CodeHub
  --external_project_info.external_service
    optional    string    body    External Service Name
  --import_members
    optional    integer    body    Indicates whether to import project members. The options are as follows: 0->Do not import project members; 1->Import project members
  --type
    optional    string    body    Project type. The options are normal and scrum.
  --visibility_level
    optional    integer    body    Whether the warehouse is a public warehouse
```

## Examples

1. Run `hcloud CodeArtsRepo CreateProjectAndRepositories/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateProjectAndRepositories/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "external_project_info": {
      "external_key_message": "value",
      "external_service": "value"
    },
    "import_members": 1,
    "project_name": "value",
    "repo_name": "value",
    "type": "value",
    "visibility_level": 1
  }
}
```

```bash
hcloud CodeArtsRepo CreateProjectAndRepositories/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  result.projectUuid
    string    Specifies the UUID of the created project.
  result.repositoryUuid
    string    UUID of the repository to be created.
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "projectUuid": "1aeda7a6070d4119b7d8b45e5641599b",
    "repositoryUuid": "02637c34ba954ab5bd37ff9537fe05b4"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
