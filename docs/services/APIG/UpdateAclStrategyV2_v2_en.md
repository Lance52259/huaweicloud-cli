# UpdateAclStrategyV2

This API is used to modify an access control policy. Only attributes acl_name, acl_type, and acl_value can be modified.

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/acls/{{acl_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --acl_id
    required    string    path    Access control policy ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --acl_name
    required    string    body    Access control policy name. It can contain 3 to 64 characters, starting with a letter. Only letters, digits, and underscores (_) are allowed.
  --acl_type
    required    string    body    Type.
    - PERMIT (whitelist)
    - DENY (blacklist)
  --acl_value
    required    string    body    One or more objects from which the access will be controlled. Separate multiple objects with commas.
    - If entity_type is set to IP, enter up to 100 IP addresses.
    - If entity_type is set to DOMAIN, enter account names. Each account name can contain up to 64 ASCII characters except commas (,). Do not use only digits. The total length cannot exceed 1024 characters.
    - If entity_type is set to DOMAIN_ID, enter account IDs. For details about how to obtain an account ID, see "Appendix" > "Obtaining an Account Name and Account ID" in this document.
  --entity_type
    required    string    body    Object type.
    - IP: IP address.
    - DOMAIN: Account name.
    - DOMAIN_ID: Account ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG UpdateAclStrategyV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG UpdateAclStrategyV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "acl_name": "test001",
    "acl_type": "PERMIT",
    "acl_value": "192.168.1.5,192.168.10.1",
    "entity_type": "IP"
  },
  "path": {
    "acl_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG UpdateAclStrategyV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  acl_name
    string    Name.
  acl_type
    string    Type.
    - PERMIT (whitelist)
    - DENY (blacklist)
  acl_value
    string    Access control objects.
  entity_type
    string    Object type.
    - IP
    - DOMAIN
    - DOMAIN_ID
  id
    string    ID.
  update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "acl_name": "acl_demo",
  "acl_type": "PERMIT",
  "acl_value": "192.168.1.5,192.168.10.1",
  "entity_type": "IP",
  "id": "7eb619ecf2a24943b099833cd24a01ba",
  "update_time": "2020-08-04T08:54:55.975856802Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:acl_type. Please refer to the support documentation"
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
  "error_code": "APIG.3006",
  "error_msg": "Access control policy 7eb619ecf2a24943b099833cd24a01ba does not exist"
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
