# ListAclPolicyBindedToApiV2

This API is used to query the access control policies that have been bound to a specified API.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/acl-bindings/binded-acls`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --api_id
    required    string    query    API ID.
  --acl_id
    optional    string    query    Access control policy ID.
  --acl_name
    optional    string    query    Access control policy name.
  --env_id
    optional    string    query    Environment ID.
  --env_name
    optional    string    query    Environment name.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListAclPolicyBindedToApiV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListAclPolicyBindedToApiV2/v2 --skeleton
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
    "acl_id": "value",
    "acl_name": "value",
    "api_id": "value",
    "env_id": "value",
    "env_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListAclPolicyBindedToApiV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  acls.[N].acl_id
    string    Access control policy ID.
  acls.[N].acl_name
    string    Access control policy name.
  acls.[N].acl_type
    string    Access control type.
    - PERMIT (whitelist)
    - DENY (blacklist)
  acls.[N].acl_value
    string    Access control objects.
  acls.[N].bind_id
    string    Binding record ID.
  acls.[N].bind_time
    string    Binding time.
  acls.[N].entity_type
    string    Object type.
    - IP: IP address
    - DOMAIN: Account name
    - DOMAIN_ID: Account ID
  acls.[N].env_id
    string    Effective environment ID.
  acls.[N].env_name
    string    Effective environment name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "acls": [
    {
      "acl_id": "7eb619ecf2a24943b099833cd24a01ba",
      "acl_name": "acl_demo",
      "acl_type": "PERMIT",
      "acl_value": "192.168.1.5,192.168.10.1",
      "bind_id": "332c5db1458a477b89b2ea741fec94a3",
      "bind_time": "2020-08-04T08:58:03Z",
      "entity_type": "IP",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE"
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:acl_name. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3002",
  "error_msg": "API 5f918d104dc84480a75166ba99efff21 does not exist"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
