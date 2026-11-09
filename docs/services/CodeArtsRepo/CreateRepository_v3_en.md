# CreateRepository

Creates a repository on a specified project with the specified name. Input parameters: repository name, template ID, whether to import project members, and home project

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `POST /v1/repositories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    body    Repository name. The options are as follows: The value can contain uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_), and must start with a letter.
  --project_uuid
    required    string    body    Specifies the UUID of a project.
  --caller
    optional    string    body    Invoker
  --description
    optional    string    body    Repository description.
  --enable_readme
    optional    integer    body    Indicates whether to allow README file generation.
  --gitignore_id
    optional    string    body    Generating the .gitignore File Based on the Programming Language
  --group_id
    optional    integer    body    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
  --import_members
    optional    integer    body    Indicates whether to import project members. The options are as follows: 0->Do not import project members; 1->Import project members
  --import_url
    optional    string    body    Encrypting the HTTPS Address of the Template Repository Using Base64
  --license_id
    optional    integer    body    License ID
  --template_id
    optional    string    body    ID of the replication template.
  --visibility_level
    optional    integer    body    Warehouse status. The options are as follows: 0: private; 20: public and read-only
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo CreateRepository/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateRepository/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "caller": "string",
    "description": "string",
    "enable_readme": 0,
    "gitignore_id": "string",
    "group_id": 0,
    "import_members": 0,
    "import_url": "string",
    "license_id": 0,
    "name": "string",
    "project_uuid": "string",
    "template_id": "string",
    "visibility_level": 0
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo CreateRepository/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.repository_uuid
    string    UUID of the repository to be created.
  status
    string    Response Status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "repository_uuid": "d161fd00d9194816a455cb3c1d6a783e"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
