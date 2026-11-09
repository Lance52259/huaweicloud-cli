# CreateResourceShare

This API is used to create a resource share. You can specify the list of resources to be shared, the list of principals in resource sharing, and the list of permissions granted to the principals.

- Service: RAM (RAM)
- API Version: v1
- Request: `POST /v1/resource-shares`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --name
    required    string    body    Name of the resource share.
  --allow_external_principals
    optional    boolean    body    Whether resources can be shared with any accounts outside the organization.
  --description
    optional    string    body    Description of the resource share.
  --permission_ids.[N]
    optional    array<string>    body    List of RAM permissions associated with the resource share. A resource type can be associated with only one RAM permission. If you do not specify a permission ID, RAM automatically associates the default permission for each resource type.
  --principals.[N]
    optional    array<string>    body    List of one or more principals associated with the resource share.
  --resource_urns.[N]
    optional    array<string>    body    List of URNs of one or more resources associated with the resource share.
  --tags.[N].key
    optional    string    body    Identifier or name of the tag key.
  --tags.[N].value
    optional    string    body    Tag value. You can set the tag value to an empty string but not to null.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RAM CreateResourceShare --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM CreateResourceShare --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "allow_external_principals": true,
    "description": "string",
    "name": "string",
    "permission_ids": [
      {}
    ],
    "principals": [
      {}
    ],
    "resource_urns": [
      {}
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RAM CreateResourceShare --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "resource_share": {
    "allow_external_principals": true,
    "created_at": "2022-09-27T03:14:08.883Z",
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
    "updated_at": "2022-09-27T03:14:08.883Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
