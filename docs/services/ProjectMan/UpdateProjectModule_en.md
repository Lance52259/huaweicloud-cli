# UpdateProjectModule

Module for Updating a Project

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `PUT /v4/projects/{{project_id}}/modules/{{module_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --module_id
    required    integer    path    Specifies the module ID.
  --module_name
    required    string    body    Module
  --owner.user_id
    required    string    body    User ID, which is a 32-digit character string.
  --description
    optional    string    body    Description
```

## Examples

1. Run `hcloud ProjectMan UpdateProjectModule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan UpdateProjectModule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "module_name": "value",
    "owner": {
      "user_id": "value"
    }
  },
  "path": {
    "module_id": 1,
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan UpdateProjectModule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
