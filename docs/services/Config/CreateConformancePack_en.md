# CreateConformancePack

This API is used to create an assignment package.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/conformance-packs`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Config CreateConformancePack --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config CreateConformancePack --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agency_name": "value",
    "name": "value",
    "template_body": "value",
    "template_key": "value",
    "template_uri": "value",
    "vars_structure": [
      {
        "var_key": "value",
        "var_value": "value"
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud Config CreateConformancePack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
