# ListAccountAssignmentsForPrincipal

This API is used to list accounts associated with a user or user group. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenter (IdentityCenter)
- API Version: v1
- Request: `GET /v1/instances/{{instance_id}}/account-assignments-for-principals`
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
  --principal_id
    required    string    query    Globally unique ID of an IAM Identity Center principal.
  --principal_type
    required    string    query    IAM Identity Center principal type.
  --account_id
    optional    string    query    Unique ID of a specified account.
  --limit
    optional    integer    query    Maximum number of results returned for each request.
  --marker
    optional    string    query    Pagination marker.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenter ListAccountAssignmentsForPrincipal --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenter ListAccountAssignmentsForPrincipal --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value"
  },
  "query": {
    "account_id": "value",
    "limit": 1,
    "marker": "value",
    "principal_id": "value",
    "principal_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenter ListAccountAssignmentsForPrincipal --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  account_assignments.[N].account_id
    string    Unique ID of an account.
  account_assignments.[N].permission_set_id
    string    Unique ID of a permission set.
  account_assignments.[N].principal_id
    string    Unique ID of a principal (for example, a user or group) in IAM Identity Center.
  account_assignments.[N].principal_type
    string    Associated principal type.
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
  "account_assignments": [
    {
      "account_id": "8c1eef3a241945f69c3d3a6b0252e783",
      "permission_set_id": "ps-389b8cf93d6aa3ad",
      "principal_id": "4b969bc6-e8ed-47ce-b62b-936319e2bcb1",
      "principal_type": "USER"
    },
    {
      "account_id": "8c1eef3a241945f69c3d3a6b0252e783",
      "permission_set_id": "ps-e0edd386c8e95a4c",
      "principal_id": "4b969bc6-e8ed-47ce-b62b-936319e2bcb1",
      "principal_type": "USER"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": null
  }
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
