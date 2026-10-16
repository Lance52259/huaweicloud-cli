# ListProjectModules

Querying the Module List of a Project

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/modules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Data returned at a time. The value ranges from 1 to 100.
  --offset
    optional    integer    query    Query offset.
```

## Examples

```bash
hcloud ProjectMan ListProjectModules --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total Number of Modules
  modules.[N].module_id
    integer    Specifies the module ID.
  modules.[N].module_name
    string    Module
  modules.[N].owner.user_id
    string    User ID, which is a 32-digit character string.
  modules.[N].owner.user_num_id
    integer    User ID
  modules.[N].owner.user_name
    string    Username.
  modules.[N].owner.nick_name
    string    Nickname of the user.
  modules.[N].deepth
    integer    Module Level
  modules.[N].is_parent
    boolean    Indicates whether a module is a parent module. The options are true (parent module) and false (non-parent module).
  modules.[N].children.[N].module_id
    integer    Specifies the module ID.
  modules.[N].children.[N].module_name
    string    Module name
  modules.[N].children.[N].owner.user_id
    string    User ID, which is a 32-digit character string.
  modules.[N].children.[N].owner.user_num_id
    integer    User ID
  modules.[N].children.[N].owner.user_name
    string    Username.
  modules.[N].children.[N].owner.nick_name
    string    Nickname of the user.
  modules.[N].children.[N].deepth
    integer    Module Level
  modules.[N].children.[N].is_parent
    boolean    Indicates whether a module is a parent module. The options are true (parent module) and false (non-parent module).
  modules.[N].children.[N].parent_module_id
    integer    Parent module ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "modules": [
    {
      "children": [
        {
          "deepth": 1,
          "is_parent": true,
          "module_id": 1,
          "module_name": "Module Demo",
          "owner": {
            "nick_name": "Module Demo",
            "user_id": "09d75cde5180d4481f91c018e89cb8e2",
            "user_name": "CBC_ProjectMan_lwx886063_06",
            "user_num_id": 4091
          },
          "parent_module_id": 1
        }
      ],
      "deepth": 1,
      "is_parent": true,
      "module_id": 1,
      "module_name": "Module Demo",
      "owner": {
        "nick_name": "Module Demo",
        "user_id": "09d75cde5180d4481f91c018e89cb8e2",
        "user_name": "CBC_ProjectMan_lwx886063_06",
        "user_num_id": 4091
      }
    }
  ],
  "total": 1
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
