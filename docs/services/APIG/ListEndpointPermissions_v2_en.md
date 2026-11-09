# ListEndpointPermissions

This API is used to query the whitelist records of a gateway's VPC endpoint service.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-endpoint/permissions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --permission
    optional    string    query    Permission account ID in format "iam:domain::domain_id". Fuzzy search is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListEndpointPermissions/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListEndpointPermissions/v2 --skeleton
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
hcloud APIG ListEndpointPermissions/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  permissions.[N].created_at
    string    Creation time.
  permissions.[N].id
    string    Record ID.
  permissions.[N].permission
    string    Permission rules.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "permissions": [
    {
      "created_at": "2021-05-07T14:10:49Z",
      "id": "e4a7ba21-1e5c-43cc-977d-4aeeacb937ec",
      "permission": "iam:domain::821a2d452de64bcdb52319967f8a06b9"
    }
  ],
  "size": 1,
  "total": 2
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIC.7314",
  "error_msg": "Endpoint service not found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIC.9007",
  "error_msg": "Failed to execute VCPEP request"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
