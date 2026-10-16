# ListDatabases

This API is used to obtain the list of databases.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/{{connection_id}}/databases`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Data connection ID
  --limit
    optional    string    query    Maximum number of data records
  --offset
    optional    string    query    Offset
```

## Examples

```bash
hcloud DataArtsStudio ListDatabases --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Number of databases connected to the current data connection
  dw_id
    string    Data connection ID
  databases.[N].database_name
    string    Database name
  databases.[N].description
    string    Database description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "databases": [
    {
      "database_name": "dlcatalog_2fe5",
      "description": null
    },
    {
      "database_name": "dlcatalog_3e24",
      "description": null
    },
    {
      "database_name": "dlcatalog_677a",
      "description": null
    },
    {
      "database_name": "dlcatalog_86e4",
      "description": null
    },
    {
      "database_name": "dlcatalog_ced5",
      "description": null
    }
  ],
  "dw_id": "f6ce0c0de8f14ba8b7fbf23486b8ec16",
  "total_count": 21
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
