# CreateProjectModule

Querying the Module List of a Project

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v4/projects/{{project_id}}/module`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --module_name
    required    string    body    Module name
  --owner.user_id
    required    string    body    User ID, which is a 32-digit character string.
  --description
    optional    string    body    Description
  --parent_module_id
    optional    integer    body    Parent module ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan CreateProjectModule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan CreateProjectModule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "Description",
    "module_name": "Module Demo",
    "owner": {
      "user_id": "09d75cde5180d4481f91c018e89cb8e2"
    },
    "parent_module_id": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan CreateProjectModule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  description
    string    Description
  module_name
    string    Module name
  module_id
    integer    Specifies the module ID.
  owner.user_id
    string    User ID, which is a 32-digit character string.
  owner.user_num_id
    integer    User ID
  owner.user_name
    string    Username.
  owner.nick_name
    string    Nickname of the user.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "Description",
  "module_id": 46691,
  "module_name": "Module Demo",
  "owner": {
    "nick_name": "Module Demo",
    "user_id": "09d75cde5180d4481f91c018e89cb8e2",
    "user_name": "CBC_ProjectMan_lwx886063_06",
    "user_num_id": 4091
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
