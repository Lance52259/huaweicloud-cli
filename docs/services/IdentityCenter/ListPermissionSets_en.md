# ListPermissionSets

This API is used to list permission sets of a specified instance. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/permission-sets`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --instance_id
    required    string    path    Globally unique ID of an IAM Identity Center instance.
  --limit
    optional    integer    query    Maximum number of results returned for each request.
  --marker
    optional    string    query    Pagination marker.
  --name
    optional    string    query    Permission set name.
  --permission_set_id
    optional    string    query    Globally unique ID of a permission set.
  --permission_urn
    optional    string    query    Global unique URN of a permission set.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenter ListPermissionSets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter ListPermissionSets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "name": "value",
    "permission_set_id": "value",
    "permission_urn": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenter ListPermissionSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  permission_sets.[N].created_date
    integer    Time when a permission set was created.
  permission_sets.[N].description
    string    Description of a permission set.
  permission_sets.[N].name
    string    Name of a permission set.
  permission_sets.[N].permission_set_id
    string    Unique ID of a permission set.
  permission_sets.[N].relay_state
    string    Used to redirect application users for federated authentication.
  permission_sets.[N].session_duration
    string    Validity period of an application user session in the ISO 8601 standard.
  permission_sets.[N].permission_urn
    string    URN of a permission set.
  page_info
    string    Pagination information.
  page_info.next_marker
    string    If present, more output is available than that included in the current response. To get the next part of the output, use this value in the request parameter in a subsequent call to the same API. You should repeat calling until the **next_marker** parameter is null in a response.
  page_info.current_count
    integer    Number of items returned on this page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": null
  },
  "permission_sets": [
    {
      "created_date": 1754290229613,
      "description": "",
      "name": "admin",
      "permission_set_id": "ps-15d767962xxxxx",
      "permission_urn": "IdentityCenter::9ec6f4f5dd28485cxxxxx:permissionSet:ins-def093a6dd69fa62/ps-15d76796xxxxxx",
      "relay_state": "",
      "session_duration": "PT1H"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
