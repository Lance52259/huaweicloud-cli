# ListTemplates

Query Project Templates

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --tracker_id
    optional    string    query    Work item type ID. The options are as follows: 2: task; 3: defect /Bug,5Epic,6Feature,7Story
```

## Examples

```bash
hcloud ProjectMan ListTemplates --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  templates.[N].id
    integer    ID of the project template.
  templates.[N].project_id
    integer    Specifies the 32-bit ID of the devcloud project.
  templates.[N].tracker_id
    integer    Work item type ID. The options are as follows: 2: task; 3: defect /Bug,5Epic,6Feature,7Story
  templates.[N].description
    string    Description of the issue details template.
  templates.[N].issue_field_config
    string    Template configuration.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"templates\": [\n      {\n          \"id\": 1793674,\n          \"project_id\": 30384422,\n          \"tracker_id\": 2,\n          \"description\": \"\",\n          \"issue_field_config\": \"\"\n      }\n  ]\n}"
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
