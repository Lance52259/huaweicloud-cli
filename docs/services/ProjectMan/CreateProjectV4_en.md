# CreateProjectV4

Creating a Project

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v4/project`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_name
    required    string    body    Project
  --project_type
    required    string    body    Project type: scrum, xboard (Kanban project), basic, phoenix (Phoenix project)
  --description
    optional    string    body    Description
  --enterprise_id
    optional    string    body    Specifies the ID of the enterprise project to be bound to the project.
  --source
    optional    string    body    Project Source
  --template_id
    optional    integer    body    ID of the project template created by the user.
```

## Examples

1. Run `hcloud ProjectMan CreateProjectV4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan CreateProjectV4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "enterprise_id": "value",
    "project_name": "value",
    "project_type": "value",
    "source": "value",
    "template_id": 1
  }
}
```

```bash
hcloud ProjectMan CreateProjectV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  project_num_id
    integer    Project ID
  project_id
    string    Project ID
  project_name
    string    Project name
  description
    string    Description
  project_type
    string    Project Type
  user_num_id
    integer    Creator ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "This is a demo.",
  "project_id": "e2da96a5d2c845e284f0ad47f8ca8cb1",
  "project_name": "dsadasdsasss",
  "project_num_id": 3056544,
  "project_type": "scrum",
  "user_num_id": 4091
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
