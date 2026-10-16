# CreateUsers

This API is used to create a DDM account. DDM accounts can be used to connect to and manage schemas. Up to 100 DDM accounts can be created for a DDM instance, and one DDM account can be associated with multiple schemas.

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v1/{{project_id}}/instances/{{instance_id}}/users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --users.[N].base_authority.[N]
    required    array<string>    body    Basic permissions of the DDM account.
    
    The value can be CREATE, DROP, ALTER, INDEX, INSERT, DELETE, UPDATE, and SELECT.
  --users.[N].name
    required    string    body    Username of the DDM account, which: 
    
    - Can include 1 to 32 characters.
    - Must start with a letter.
    - Can contain only letters, digits, and underscores (_).
  --users.[N].password
    required    string    body    Password of the DDM account.
  --users.[N].databases.[N].name
    optional    string    body    Name of the associated schema.
  --users.[N].description
    optional    string    body    Description of the DDM account, which cannot exceed 256 characters. This parameter is left empty by default.
```

## Examples

1. Run `hcloud DDM CreateUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM CreateUsers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "users": [
      {
        "base_authority": [
          {}
        ],
        "databases": [
          {
            "name": "value"
          }
        ],
        "description": "value",
        "name": "value",
        "password": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM CreateUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "users": [
    {
      "name": "DDMuser1"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
