# SearchResourceShareAssociations

This API is used to search for the principals and resources associated with a resource share you created.

- Service: RAM (RAM)
- API Version: v1
- Request: `POST /v1/resource-share-associations/search`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RAM SearchResourceShareAssociations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM SearchResourceShareAssociations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "association_status": "string",
    "association_type": "principal",
    "limit": 0,
    "marker": "string",
    "principal": "string",
    "resource_ids": [
      {}
    ],
    "resource_share_ids": [
      {}
    ],
    "resource_urn": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RAM SearchResourceShareAssociations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resource_share_associations.[N].associated_entity
    string    Associated entity. It can be the resource URN, account ID, URN of the root OU,or URN of another OU.
  resource_share_associations.[N].association_type
    string    Entity type in the association.
  resource_share_associations.[N].created_at
    string    Time when the association was created.
  resource_share_associations.[N].updated_at
    string    Time when the association was last updated.
  resource_share_associations.[N].external
    boolean    Whether the principle is in the same organization as the resource owner.
  resource_share_associations.[N].resource_share_id
    string    ID of the resource share.
  resource_share_associations.[N].resource_share_name
    string    Name of the resource share.
  resource_share_associations.[N].status
    string    Status of the association.
  resource_share_associations.[N].status_message
    string    Description of the status to the association.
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
