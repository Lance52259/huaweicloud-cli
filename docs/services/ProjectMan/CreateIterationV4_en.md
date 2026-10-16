# CreateIterationV4

Creating a Scrum Project Iteration

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v4/projects/{{project_id}}/iteration`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --begin_time
    required    string    body    Start time, in the format of year-month-day.
  --end_time
    required    string    body    End time, in the format of year-month-day.
  --name
    required    string    body    Title
  --description
    optional    string    body    Description
```

## Examples

1. Run `hcloud ProjectMan CreateIterationV4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan CreateIterationV4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "begin_time": "value",
    "description": "value",
    "end_time": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan CreateIterationV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  id
    integer    Identifies a sprint.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": 328652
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
