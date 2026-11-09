# SearchResourceShareInvitation

This API is used to search for a resource sharing invitation based on certain search criteria.

- Service: RAM (RAM)
- API Version: v1
- Request: `POST /v1/resource-share-invitations/search`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --limit
    optional    integer    body    Maximum number of entries that can be displayed on a page.
  --marker
    optional    string    body    Paging location marker. The query starts from the next piece of data indexed by this parameter. You do not need to specify this parameter when you query resources on the first page. When you query resources on subsequent pages, set this parameter to the location returned in the response body for the previous query.
  --resource_share_ids.[N]
    optional    array<string>    body    List of resource share IDs.
  --resource_share_invitation_ids.[N]
    optional    array<string>    body    List of resource sharing invitation IDs.
  --status
    optional    string    body    Status of the resource sharing invitation.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RAM SearchResourceShareInvitation --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM SearchResourceShareInvitation --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "limit": 0,
    "marker": "string",
    "resource_share_ids": [
      {}
    ],
    "resource_share_invitation_ids": [
      {}
    ],
    "status": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RAM SearchResourceShareInvitation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resource_share_invitations.[N].receiver_account_id
    string    ID of the account that receives the resource sharing invitation.
  resource_share_invitations.[N].resource_share_id
    string    ID of the resource share.
  resource_share_invitations.[N].resource_share_name
    string    Name of the resource share.
  resource_share_invitations.[N].resource_share_invitation_id
    string    ID of the resource sharing invitation.
  resource_share_invitations.[N].sender_account_id
    string    ID of the account that sends a resource sharing invitation.
  resource_share_invitations.[N].status
    string    Status of the resource sharing invitation.
  resource_share_invitations.[N].created_at
    string    Time when the invitation was created.
  resource_share_invitations.[N].updated_at
    string    Time when the invitation was last updated.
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
  "resource_share_invitations": [
    {
      "created_at": "2022-09-23T06:43:43.999Z",
      "receiver_account_id": "string",
      "resource_share_id": "string",
      "resource_share_invitation_id": "string",
      "resource_share_name": "string",
      "sender_account_id": "string",
      "status": "string",
      "updated_at": "2022-09-23T06:43:43.999Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
