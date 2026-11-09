# CreateProjectV4

Creating a Project

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v4/project`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan CreateProjectV4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan CreateProjectV4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "This is an example.",
    "enterprise_id": "This is an example.",
    "project_name": "Initializing the Demo",
    "project_type": "scrum",
    "source": "AGC",
    "template_id": 358
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan CreateProjectV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
