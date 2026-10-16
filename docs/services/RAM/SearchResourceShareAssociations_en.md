# SearchResourceShareAssociations

This API is used to search for the principals and resources associated with a resource share you created.

- Service: RAM (RAM)
- API Version: v1
- Request: `POST /v1/resource-share-associations/search`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --association_type
    required    string    body    Association type (principal or resource).
  --association_status
    optional    string    body    Status of the association.
  --limit
    optional    integer    body    Maximum number of entries that can be displayed on a page.
  --marker
    optional    string    body    Page marker.
  --principal
    optional    string    body    Principal associated with the resource share.
  --resource_ids.[N]
    optional    array<string>    body    List of resource IDs.
  --resource_share_ids.[N]
    optional    array<string>    body    List of resource share IDs.
  --resource_urn
    optional    string    body    URN of the resource associated with the resource share.
```

## Examples

1. Run `hcloud RAM SearchResourceShareAssociations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM SearchResourceShareAssociations --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "association_status": "value",
    "association_type": "value",
    "limit": 1,
    "marker": "value",
    "principal": "value",
    "resource_ids": [
      {}
    ],
    "resource_share_ids": [
      {}
    ],
    "resource_urn": "value"
  }
}
```

```bash
hcloud RAM SearchResourceShareAssociations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2000,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "resource_share_associations": [
    {
      "associated_entity": "string",
      "association_type": "string",
      "created_at": "2022-09-19T02:10:16.960Z",
      "external": true,
      "resource_share_id": "string",
      "resource_share_name": "string",
      "status": "string",
      "status_message": "string",
      "updated_at": "2022-09-19T02:10:16.960Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
