# CreateConformancePack

This API is used to create an assignment package.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/conformance-packs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Specifies the language of conformance package information. The default name is **en-us**.
  --domain_id
    required    string    path    Specifies the domain ID.
  --name
    required    string    body    Specifies the assignment package name.
  --agency_name
    optional    string    body    Specifies the agency name. The agency needs to authorize ResourceFormation to invoke the Config APIs for creating, updating, deleting an assignment.
  --template_body
    optional    string    body    Specifies the content of a custom assignment package.
  --template_key
    optional    string    body    Specifies the name of a built-in assignment package template.
  --template_uri
    optional    string    body    Specifies the URL address of the OBS bucket where an assignment package template was stored.
  --vars_structure.[N].var_key
    optional    string    body    Specifies the name of a parameter.
  --vars_structure.[N].var_value
    optional    object    body    Specifies the value of a parameter.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config CreateConformancePack --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config CreateConformancePack --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_name": "string",
    "name": "string",
    "template_body": "string",
    "template_key": "string",
    "template_uri": "string",
    "vars_structure": [
      {
        "var_key": "string",
        "var_value": {}
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config CreateConformancePack --cli-profile=profileName --cli-jsonInput=request.json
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
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
