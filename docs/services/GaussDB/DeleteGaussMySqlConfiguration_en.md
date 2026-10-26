# DeleteGaussMySqlConfiguration

This API is used to delete a specified parameter template.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/configurations/{{configuration_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --configuration_id
    required    string    path    Parameter template ID.
```

## Examples

```bash
hcloud GaussDB DeleteGaussMySqlConfiguration --cli-profile=profileName --project_id=value --configuration_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  configuration_id
    string    Parameter template ID.
  configuration_name
    string    Parameter template name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration_id": "887ea0d1bb0843c49e8d8e5a09a95652pr07",
  "configuration_name": "myparameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
