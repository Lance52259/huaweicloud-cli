# ListInternalEndpointPermissions

This API is used to query the private network access whitelist records.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/internal-endpoint/permissions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    ID of an SWR Enterprise Edition instance
  --limit
    optional    integer    query    Number of returned records. The default value is **10**, and the maximum value is **500**. Note: The **offset** and **limit** parameters must be used together.
  --offset
    optional    integer    query    Start index. The default value is **0**. Note: The **offset** and **limit** parameters must be used together.
  --permission
    optional    string    query    Permission ID, which is used to filter whitelist permissions. The format is *iam:domain::domain_id*.
    *domain_id* indicates the account ID of the authorized user,
    for example, **iam:domain::6e9dfd51d1124e8d8498dce894923a0d**. Fuzzy search is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInternalEndpointPermissions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInternalEndpointPermissions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "permission": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInternalEndpointPermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  permissions.[N].id
    string    Permission UUID
  permissions.[N].permission
    string    Permission content
  permissions.[N].permission_type
    string    Permission type.
    Options:
    - **domainId**: indicates the IDs of whitelisted accounts that can create VPC endpoints to connect to the VPC endpoint service.
    - **orgPath**: indicates the whitelisted organization paths that can create VPC endpoints to connect to the VPC endpoint service.
  permissions.[N].created_at
    string    Time when a whitelist record is added. The UTC time format YYYY-MM-DDTHH:MM:SSZ is used.
  permissions.[N].protected
    boolean    Whether the private network access whitelist is protected. If the value is **true**, no record cannot be added or deleted.
  total_count
    integer    Total number of whitelist records that meet the search criteria
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "permissions": [
    {
      "created_at": "2025-08-21T03:13:34Z",
      "id": "f2659906-c622-480a-83e9-ef42bdb67b90",
      "permission": "iam:domain::fc973eea581490998e82ea11a1d0101",
      "permission_type": "domainId",
      "protected": false
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
