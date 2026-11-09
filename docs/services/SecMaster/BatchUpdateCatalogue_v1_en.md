# BatchUpdateCatalogue

This API is used to batch modify custom directories.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/catalogues/batch-update`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster BatchUpdateCatalogue/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster BatchUpdateCatalogue/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "catalogue_infos": [
      {
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "is_display": true,
        "second_alias_en": "Situation Overview",
        "second_alias_zh": "situation"
      }
    ],
    "is_card_area": true,
    "is_navigation": true,
    "landing_page": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "parent_alias_en": "Situation Overview",
    "parent_alias_zh": "situation",
    "parent_catalogue": "situation"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster BatchUpdateCatalogue/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
