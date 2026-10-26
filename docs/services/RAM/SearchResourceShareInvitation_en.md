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
    "limit": 1,
    "marker": "value",
    "resource_share_ids": [
      {}
    ],
    "resource_share_invitation_ids": [
      {}
    ],
    "status": "value"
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
