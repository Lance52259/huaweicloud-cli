# SearchResourceShares

This API is used to search for the details about the resource share that you have created or that shared with you.

- Service: RAM (RAM)
- API Version: v1
- Request: `POST /v1/resource-shares/search`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --resource_owner
    required    string    body    Whether the resource share is created by you (self) or shared with you (other-accounts).
  --limit
    optional    integer    body    Maximum number of entries that can be displayed on a page.
  --marker
    optional    string    body    Page marker.
  --name
    optional    string    body    Name of the resource share.
  --permission_id
    optional    string    body    Permission ID.
  --resource_share_ids.[N]
    optional    array<string>    body    List of resource share IDs.
  --resource_share_status
    optional    string    body    Status of the resource share.
  --tag_filters.[N].key
    optional    string    body    Identifier or name of the tag key.
  --tag_filters.[N].values.[N]
    optional    array<string>    body    List of values for the tag key.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RAM SearchResourceShares --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM SearchResourceShares --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "limit": 0,
    "marker": "string",
    "name": "string",
    "permission_id": "string",
    "resource_owner": "self",
    "resource_share_ids": [
      {}
    ],
    "resource_share_status": "string",
    "tag_filters": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RAM SearchResourceShares --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resource_shares.[N].id
    string    ID of the resource share.
  resource_shares.[N].name
    string    Name of the resource share.
  resource_shares.[N].description
    string    Description of the resource share.
  resource_shares.[N].allow_external_principals
    boolean    Whether resources can be shared with any accounts outside the organization.
  resource_shares.[N].owning_account_id
    string    ID of the resource owner in a resource share.
  resource_shares.[N].status
    string    Status of the resource share.
  resource_shares.[N].tags.[N].key
    string    Identifier or name of the tag key.
  resource_shares.[N].tags.[N].value
    string    Tag value. You can set the tag value to an empty string but not to null.
  resource_shares.[N].created_at
    string    Time when the resource share was created.
  resource_shares.[N].updated_at
    string    Time when the resource share was last updated.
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
  "resource_shares": [
    {
      "allow_external_principals": true,
      "created_at": "2023-01-06T08:24:55.638Z",
      "description": "string",
      "id": "string",
      "name": "string",
      "owning_account_id": "string",
      "status": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "updated_at": "2023-01-06T08:24:55.638Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
