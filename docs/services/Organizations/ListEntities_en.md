# ListEntities

This API is used to list all the entities (roots, OUs, and accounts) in an organization. It can be called only from the organization's management account or from a member account that is a delegated administrator for a cloud service. You can filter entities you want to view by specifying the parent OU ID and child OU ID.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/entities`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --child_id
    optional    string    query    Unique ID of the child node (OU).
  --limit
    optional    integer    query    Maximum number of results on a page.
  --marker
    optional    string    query    Pagination marker.
  --parent_id
    optional    string    query    Unique ID of the parent node (root OU or another OU).
```

## Examples

1. Run `hcloud Organizations ListEntities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations ListEntities --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "child_id": "value",
    "limit": 1,
    "marker": "value",
    "parent_id": "value"
  }
}
```

```bash
hcloud Organizations ListEntities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "entities": [
    {
      "id": "r-1ipjropk1htpbwsd9v06faef6ls48o",
      "name": "\u003eXm0g]]sW9KS2]kJ\u003cbToX\u003e1wu?S-?63MH]Of^D8CwZn\\L2qak7nd\u003ch5IkFlp^Nc5",
      "type": "account"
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
