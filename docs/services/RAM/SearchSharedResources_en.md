# SearchSharedResources

This API is used to search for the resources that you share or are shared with you.

- Service: RAM (RAM)
- API Version: v1
- Request: `POST /v1/shared-resources/search`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RAM SearchSharedResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM SearchSharedResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "limit": 0,
    "marker": "string",
    "principal": "string",
    "resource_ids": [
      {}
    ],
    "resource_owner": "self",
    "resource_region": "string",
    "resource_share_ids": [
      {}
    ],
    "resource_type": "string",
    "resource_urns": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RAM SearchSharedResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  shared_resources.[N].resource_urn
    string    Uniform resource name of the resource.
  shared_resources.[N].created_at
    string    Time when the resource was associated with the resource share.
  shared_resources.[N].updated_at
    string    Time when the resource share was last updated.
  shared_resources.[N].resource_type
    string    Resource type.
  shared_resources.[N].resource_share_id
    string    ID of the resource share associated with the resource.
  shared_resources.[N].status
    string    Status of the association.
  page_info.previous_marker
    string    Marker of the previous page.
  page_info.next_marker
    string    Marker of the next page.
  page_info.current_count
    integer    Number of pages.
```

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
