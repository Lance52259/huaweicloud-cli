# UpdateConformancePack

This API is used to update a conformance package.

- Service: Config (Config)
- API Version: v1
- Request: `PUT /v1/resource-manager/domains/{{domain_id}}/conformance-packs/{{conformance_pack_id}}`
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
  --name
    required    string    body    Specifies the conformance package name.
  --vars_structure.[N].var_key
    optional    string    body    Specifies the name of a parameter.
  --vars_structure.[N].var_value
    optional    object    body    Specifies the value of a parameter.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config UpdateConformancePack --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config UpdateConformancePack --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "name": "value",
    "vars_structure": [
      {
        "var_key": "value",
        "var_value": "value"
      }
    ]
  },
  "path": {
    "conformance_pack_id": "value",
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config UpdateConformancePack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  agency_name
    string    Specifies the agency name.
  created_at
    string    Specifies the time when an assignment package was created.
  created_by
    string    Creator
  deployment_id
    string    Specifies the deployment ID.
  error_message
    string    Specifies the error message when you failed to deploy or delete an assignment package.
  id
    string    Specifies the ID of an assignment package.
  name
    string    Specifies the assignment package name.
  stack_id
    string    Specifies the unique ID of a resource stack.
  stack_name
    string    Specifies the name of a resource stack.
  status
    string    Specifies the deployment status of an assignment package.
  template_key
    string    The name of a predefined conformance package
  template_uri
    string    The OBS address of a conformance package
  updated_at
    string    Specifies the time when an assignment package was updated.
  vars_structure
    array    Specifies the parameters of an assignment package.
  vars_structure.var_key
    string    Specifies the name of a parameter.
  vars_structure.var_value
    object    Specifies the value of a parameter.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency_name": "string",
  "created_at": "string",
  "created_by": "string",
  "deployment_id": "string",
  "error_message": "string",
  "id": "string",
  "name": "string",
  "stack_id": "string",
  "stack_name": "string",
  "status": "CREATE_SUCCESSFUL",
  "template_key": "string",
  "template_uri": "string",
  "updated_at": "string",
  "vars_structure": [
    {
      "var_key": "string",
      "var_value": {}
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
