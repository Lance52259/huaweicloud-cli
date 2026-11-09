# DisassociateResourceShare

This API is used to disassociate specified principals or resources from a specified resource share. The principals can choose to leave the specified resource share.

- Service: RAM (RAM)
- API Version: v1
- Request: `POST /v1/resource-shares/{{resource_share_id}}/disassociate`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --resource_share_id
    required    string    path    ID of the resource share.
  --principals.[N]
    optional    array<string>    body    List of one or more principals associated with the resource share.
  --resource_urns.[N]
    optional    array<string>    body    List of URNs of one or more resources associated with the resource share.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RAM DisassociateResourceShare --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM DisassociateResourceShare --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "principals": [
      {}
    ],
    "resource_urns": [
      {}
    ]
  },
  "path": {
    "resource_share_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RAM DisassociateResourceShare --cli-profile=profileName --cli-jsonInput=request.json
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_share_associations": [
    {
      "associated_entity": "string",
      "association_type": "string",
      "created_at": "2022-08-22T11:53:04.912Z",
      "external": true,
      "resource_share_id": "string",
      "resource_share_name": "string",
      "status": "string",
      "status_message": "string",
      "updated_at": "2022-08-22T11:53:04.912Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
