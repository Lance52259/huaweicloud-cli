# CreateProjectAndforkRepositories

After a warehouse is created, the following parameters are transferred to the fork warehouse: warehouse name, whether to import project members, and home project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `POST /v2/projects/repositories/fork`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_name
    required    string    body    Project name. The options are as follows: The value can contain uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_), and must start with a letter.
  --repo_name
    required    string    body    Repository name. The options are as follows: The value can contain uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_), and must start with a letter.
  --template_id
    required    string    body    ID of the replication template.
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo CreateProjectAndforkRepositories/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateProjectAndforkRepositories/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "external_project_info": {
      "external_key_message": "string",
      "external_service": "string"
    },
    "import_members": 0,
    "project_name": "string",
    "repo_name": "string",
    "template_id": "string",
    "type": "string",
    "visibility_level": 0
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo CreateProjectAndforkRepositories/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
    "projectUuid": "278a03286efe45c6b788122bfc166976",
    "repositoryUuid": "9a780fd55cd64333b668ba26132629d2"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
