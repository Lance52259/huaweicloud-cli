# ShowConformancePack

This API is used to query an assignment package by ID.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/conformance-packs/{{conformance_pack_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --conformance_pack_id
    required    string    path    Specifies the ID of an assignment package.
  --domain_id
    required    string    path    Specifies the domain ID.
```

## Examples

```bash
hcloud Config ShowConformancePack --cli-profile=profileName --conformance_pack_id=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Specifies the ID of an assignment package.
  name
    string    Specifies the assignment package name.
  stack_id
    string    Specifies the unique ID of a resource stack.
  stack_name
    string    Specifies the name of a resource stack.
  deployment_id
    string    Specifies the deployment ID.
  created_at
    string    Specifies the time when an assignment package was created.
  updated_at
    string    Specifies the time when an assignment package was updated.
  template_key
    string    The name of a predefined conformance package
  template_uri
    string    The OBS address of a conformance package
  agency_name
    string    Specifies the agency name.
  status
    string    Specifies the deployment status of an assignment package.
  error_message
    string    Specifies the error message when you failed to deploy or delete an assignment package.
  vars_structure.[N].var_key
    string    Specifies the name of a parameter.
  vars_structure.[N].var_value
    object    Specifies the value of a parameter.
  created_by
    string    Creator
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2023-02-28T09:39:19Z",
  "deployment_id": "deployment_id_1234",
  "error_message": "policy assignments exceed quota",
  "id": "a0123456789",
  "name": "conformance_pack_name-e35r",
  "stack_id": "stack-id-1234",
  "stack_name": "stack-name-1234",
  "status": "CREATE_FAILED",
  "updated_at": "2023-02-28T09:39:19Z",
  "vars_structure": [
    {
      "var_key": "test",
      "var_value": "test"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
