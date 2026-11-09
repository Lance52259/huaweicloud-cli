# UpdateResourceShare

This API is used to modify the properties of a resource share.

- Service: RAM (RAM)
- API Version: v1
- Request: `PUT /v1/resource-shares/{{resource_share_id}}`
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
  --name
    required    string    body    Name of the resource share.
  --allow_external_principals
    optional    boolean    body    Whether resources can be shared with any accounts outside the organization.
  --description
    optional    string    body    Description of the resource share.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RAM UpdateResourceShare --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM UpdateResourceShare --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "allow_external_principals": true,
    "description": "string",
    "name": "string"
  },
  "path": {
    "resource_share_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RAM UpdateResourceShare --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resource_share.id
    string    ID of the resource share.
  resource_share.name
    string    Name of the resource share.
  resource_share.description
    string    Description of the resource share.
  resource_share.allow_external_principals
    boolean    Whether resources can be shared with any accounts outside the organization.
  resource_share.owning_account_id
    string    ID of the resource owner in a resource share.
  resource_share.status
    string    Status of the resource share.
  resource_share.tags.[N].key
    string    Identifier or name of the tag key.
  resource_share.tags.[N].value
    string    Tag value. You can set the tag value to an empty string but not to null.
  resource_share.created_at
    string    Time when the resource share was created.
  resource_share.updated_at
    string    Time when the resource share was last updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_share": {
    "allow_external_principals": true,
    "created_at": "2023-01-30T11:29:17.578Z",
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
    "updated_at": "2023-01-30T11:29:17.578Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
