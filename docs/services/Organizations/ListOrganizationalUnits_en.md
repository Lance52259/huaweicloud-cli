# ListOrganizationalUnits

This API is used to list all OUs in an organization. If a parent OU is specified, this API will return a list of all the OUs contained in the specified parent OU. This API can be called only from the organization's management account or from a member account that is a delegated administrator for a cloud service.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/organizational-units`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    Maximum number of results on a page.
  --marker
    optional    string    query    Pagination marker.
  --parent_id
    optional    string    query    Unique ID of the parent node (root OU or another OU).
```

## Examples

```bash
hcloud Organizations ListOrganizationalUnits --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "organizational_units": [
    {
      "created_at": "2022-09-23T07:27:28Z",
      "id": "ou-taowxgy4xbme6m4x3c2iijbxw7yj8fcw",
      "name": "autoOU0923152729270Pkgk",
      "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:ou:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/ou-taowxgy4xbme6m4x3c2iijbxw7yj8fcw"
    }
  ],
  "page_info": {
    "current_count": 100,
    "next_marker": "ou-taowxgy4xbme6m4x3c2iijbxw7yj8fcw"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
