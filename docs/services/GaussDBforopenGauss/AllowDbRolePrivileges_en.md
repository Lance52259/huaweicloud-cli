# AllowDbRolePrivileges

This API is used to configure permissions of a database role for a specified instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3.1/{{project_id}}/instances/{{instance_id}}/db-privilege`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --db_name
    required    string    body    **Definition**:
    Database name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --user.name
    required    string    body    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --user.readonly
    required    boolean    body    **Definition**:
    Database role permissions.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --user.schema
    required    string    body    **Definition**:
    Schema name.
    **Constraints**:
    A schema name cannot be the same as the name of a template database or an existing schema.  Template databases include postgres, template0, template1.  Existing schemas include public and information_schema.
    **Range**:
    A schema name can contain 1 to 63 characters. Only letters, digits, and underscores (_) are allowed. It cannot start with pg or a digit.
    **Default Value**:
    N/A
  --user.default_privilege_grantee
    optional    string    body    **Definition**:
    Database user/role name. This field indicates that the permissions of this user/role are granted to other users/roles.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss AllowDbRolePrivileges --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss AllowDbRolePrivileges --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "db_name": "value",
    "user": {
      "default_privilege_grantee": "value",
      "name": "value",
      "readonly": true,
      "schema": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss AllowDbRolePrivileges --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
