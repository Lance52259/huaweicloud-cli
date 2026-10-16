# BatchUpdateCatalogue

This API is used to batch modify custom directories.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/catalogues/batch-update`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --catalogue_infos.[N].id
    optional    string    body    Directory code.
  --catalogue_infos.[N].is_display
    optional    boolean    body    Whether to display.
  --catalogue_infos.[N].second_alias_en
    optional    string    body    Level-2 directory alias.
  --catalogue_infos.[N].second_alias_zh
    optional    string    body    Level-2 directory alias.
  --is_card_area
    optional    boolean    body    Whether to display the card area.
  --is_navigation
    optional    boolean    body    Whether to display the breadcrumb navigation.
  --landing_page
    optional    string    body    Landing page.
  --parent_alias_en
    optional    string    body    Level-1 directory alias.
  --parent_alias_zh
    optional    string    body    Level-1 directory alias.
  --parent_catalogue
    optional    string    body    Level-1 directory name.
```

## Examples

1. Run `hcloud SecMaster BatchUpdateCatalogue/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster BatchUpdateCatalogue/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "catalogue_infos": [
      {
        "id": "value",
        "is_display": true,
        "second_alias_en": "value",
        "second_alias_zh": "value"
      }
    ],
    "is_card_area": true,
    "is_navigation": true,
    "landing_page": "value",
    "parent_alias_en": "value",
    "parent_alias_zh": "value",
    "parent_catalogue": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster BatchUpdateCatalogue/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    **Definition**
    Error code.
    **Range**
    N/A
  message
    string    **Definition**
    Error description.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "message": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
