# ListAppCatalogs

Queries application categories.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v1/{{project_id}}/app-center/app-catalogs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud Workspace ListAppCatalogs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].id
    string    Unique ID.
  items.[N].catalog_zh
    string    Category description, in Chinese.
  items.[N].catalog_en
    string    Category description, in English.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "catalog_en": "Description of the category information.",
      "catalog_zh": "Category description.",
      "id": 1254678
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
