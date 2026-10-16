# SearchSharedResources

This API is used to search for the resources that you share or are shared with you.

- Service: RAM (RAM)
- API Version: v1
- Request: `POST /v1/shared-resources/search`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --resource_owner
    required    string    body    Resource owner (self or other-accounts) of the resource share.
  --limit
    optional    integer    body    Maximum number of entries that can be displayed on a page.
  --marker
    optional    string    body    Page marker.
  --principal
    optional    string    body    Principal associated with the resource share.
  --resource_ids.[N]
    optional    array<string>    body    List of resource IDs.
  --resource_region
    optional    string    body    Region where the resource is located.
  --resource_share_ids.[N]
    optional    array<string>    body    List of resource share IDs.
  --resource_type
    optional    string    body    Resource type.
  --resource_urns.[N]
    optional    array<string>    body    List of resource URNs.
```

## Examples

1. Run `hcloud RAM SearchSharedResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM SearchSharedResources --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "limit": 1,
    "marker": "value",
    "principal": "value",
    "resource_ids": [
      {}
    ],
    "resource_owner": "value",
    "resource_region": "value",
    "resource_share_ids": [
      {}
    ],
    "resource_type": "value",
    "resource_urns": [
      {}
    ]
  }
}
```

```bash
hcloud RAM SearchSharedResources --cli-profile=profileName --cli-jsonInput=request.json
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
  "shared_resources": [
    {
      "created_at": "2022-09-19T02:32:23.735Z",
      "resource_share_id": "string",
      "resource_type": "string",
      "resource_urn": "string",
      "status": "string",
      "updated_at": "2022-09-19T02:32:23.735Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
