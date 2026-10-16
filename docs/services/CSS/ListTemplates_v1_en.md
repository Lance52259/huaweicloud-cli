# ListTemplates

This API is used to query the template list.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/lgsconf/template`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    optional    string    query    Template type. **custom** indicates a user-defined template, and **system** indicates a system template. If this parameter is not specified, the system searches for both user-defined templates and system templates by default.
```

## Examples

```bash
hcloud CSS ListTemplates/v1 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  systemTemplates.[N].id
    string    Configuration file ID.
  systemTemplates.[N].name
    string    Configuration file name.
  systemTemplates.[N].confContent
    string    Configuration file content.
  systemTemplates.[N].desc
    string    Description.
  customTemplates.[N].id
    string    Configuration file ID.
  customTemplates.[N].name
    string    Configuration file name.
  customTemplates.[N].confContent
    string    Configuration file content.
  customTemplates.[N].desc
    string    Description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "customTemplates": [
    {
      "confContent": "xxxxxxxx",
      "desc": "From ES to an ES security cluster",
      "id": "2e16fbba-49bf-4690-93af-3f89025c6523",
      "name": "es_to_https_es"
    }
  ],
  "systemTemplates": [
    {
      "confContent": "xxxxxxxx",
      "desc": "logstash config for es",
      "id": "a03b1791-6dc6-453d-961d-88939adc82aa",
      "name": "elasticsearch"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
