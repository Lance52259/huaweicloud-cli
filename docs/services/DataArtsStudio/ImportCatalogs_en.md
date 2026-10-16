# ImportCatalogs

Used to import themes.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/design/catalogs/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --action-id
    required    string    query    Action to be performed.
    Options:
    - start-import: The import starts.
  --skip-exist
    optional    boolean    query    Indicates whether to overwrite the existing theme.
  --file
    required    file    formData    Excel file used for importing themes. The file size must be less than 4 MB and the number of lines must be less than 3000.
```

## Examples

1. Run `hcloud DataArtsStudio ImportCatalogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ImportCatalogs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action-id": "value",
    "skip-exist": true
  }
}
```

```bash
hcloud DataArtsStudio ImportCatalogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.uuid
    string    Unique ID returned by the import API
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "uuid": "fd653968-864b-45f6-9842-2b125d2dbfb9"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "data": {}
}
```
### Error response example (HTTP 401)

```json
{
  "data": {}
}
```
### Error response example (HTTP 403)

```json
{
  "data": {}
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
