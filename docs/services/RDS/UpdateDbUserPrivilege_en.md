# UpdateDbUserPrivilege

Database Account Authorization。

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/db-user-privilege`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID。
  --authorization_type
    required    string    body    Authorization SQL type,Enumeration： 1、ROLE(The following permissions can be set for a specified user:) 2、RECYCLING_ROLE(The following permissions can be revoked from a specified user:) 3、SYSTEM_ROLE(The following system roles can be assigned to specified users:) 4、RECYCLING_SYSTEM_ROLE(The following system roles can be reclaimed from a specified user:)
  --privileges.[N]
    required    array<string>    body    Set of permissions that can be set by users. 1、This parameter is required when privilege_type is set to Role,Enumeration： CREATEDB CREATEROLE LOGIN REPLICATION 2、This parameter is required when privilege_type is set to RECYCLING_ROLE,Enumeration： NOCREATEDB NOCREATEROLE NOLOGIN NOREPLICATION 3、This parameter is required when privilege_type is set to SYSTEM_ROLE /RECYCLING_ SYSTEM_ROLE,Enumeration： pg_monitor pg_signal_backend root
  --user_name
    required    string    body    Account, which is associated with the database.
```

## Examples

1. Run `hcloud RDS UpdateDbUserPrivilege --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS UpdateDbUserPrivilege --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "authorization_type": "value",
    "privileges": [
      {}
    ],
    "user_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS UpdateDbUserPrivilege --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
