# ListOuDetails

Queries OUs.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/ous`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Limits the quantity of returned desktops in pagination query. If this parameter is not specified, all desktops that meet the search criteria are returned.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --ou_name
    optional    string    query    OU name.
```

## Examples

```bash
hcloud Workspace ListOuDetails --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  ous.[N].id
    string    OU ID.
  ous.[N].domain_id
    string    Domain ID.
  ous.[N].domain
    string    Domain name.
  ous.[N].ou_name
    string    OU name.
  ous.[N].ou_dn
    string    ouDn.
  ous.[N].description
    string    Description.
  total_count
    integer    Total number of OU records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ous": [
    {
      "description": "",
      "domain": "wksmanager.wks.com",
      "domain_id": "wksmanager.wks.com",
      "id": "2c90833f7f435594017f446a684b0017",
      "ou_name": "wggou"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
