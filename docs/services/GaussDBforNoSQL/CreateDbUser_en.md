# CreateDbUser

This API is used to create a database account for a GeminiDB Redis instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/redis/instances/{{instance_id}}/db-users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --users.[N].databases.[N]
    optional    array<string>    body    All databases that the account has operation permissions for. Specify at least one database or set this parameter to all, indicating that all databases are selected.
  --users.[N].name
    optional    string    body    Account name. This parameter cannot be empty.
    It must start with a letter and contain up to 36 characters, including only numbers, letters, hyphens (-), and underscores (_).
  --users.[N].password
    optional    string    body    Account password.
    The password can contain 8 to 32 characters.
    The password must contain at least two of the following types: uppercase letters, lowercase letters, digits, and special characters. The following special characters are allowed: ~!@#%^*-_=+?$ ()&
  --users.[N].privilege
    optional    string    body    Account permissions.
    - ReadOnly, indicating that the account has read-only permissions.
    - ReadWrite, indicating that the account has read and write permissions.
```

## Examples

1. Run `hcloud GaussDBforNoSQL CreateDbUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL CreateDbUser --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "users": [
      {
        "databases": [
          {}
        ],
        "name": "value",
        "password": "value",
        "privilege": "value"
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
hcloud GaussDBforNoSQL CreateDbUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
