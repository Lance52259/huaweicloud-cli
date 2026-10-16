# ListUsers

This API is used to query the user information of the source database.

- Service: DRS (DRS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/jobs/{{job_id}}/get-src-user`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud DRS ListUsers/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
  is_global_password
    string    Whether to use the global password.
  message
    string    Error code.
  user_list.[N].id
    string    Account ID.
  user_list.[N].account
    string    Account.
  user_list.[N].comment
    string    Note.
  user_list.[N].is_transfer
    boolean    Whether to support migration.
  user_list.[N].privileges
    string    Permission.
  user_list.[N].password
    string    Password.
  user_list.[N].roles.[N]
    array<string>    Role of the account.
  user_list.[N].selected
    boolean    Whether to select.
  user_list.[N].no_privileges
    string    User permissions that cannot be synchronized.
  user_list.[N].parent_account
    string    Parent account.
  user_list.[N].no_parent_account
    string    The parent user whose parent-child relationship cannot be synchronized.
  roles_list.[N].role
    string    Role.
  roles_list.[N].comment
    string    Note.
  roles_list.[N].is_transfer
    boolean    Whether migration is supported.
  roles_list.[N].privileges
    string    Roles permissions.
  roles_list.[N].inherits_roles.[N]
    array<string>    Inherited role.
  roles_list.[N].selected
    boolean    Whether to select.
  is_success
    boolean    Whether the operation succeeded
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message": "SUCCESS",
  "roles_list": [
    {
      "comment": "",
      "inherits_roles": [
        "admin.roletest1",
        "admin.roletest3",
        "fastunit.roletest1"
      ],
      "is_transfer": true,
      "privileges": "GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, DROP, RELOAD, PROCESS, REFERENCES, INDEX, ALTER, SHOW DATABASES, CREATE TEMPORARY TABLES, LOCK TABLES, EXECUTE, REPLICATION SLAVE, REPLICATION CLIENT, CREATE VIEW, SHOW VIEW, CREATE ROUTINE, ALTER ROUTINE, CREATE USER, EVENT, TRIGGER ON *.* GRANT XA_RECOVER_ADMIN ON *.*",
      "role": "admin.roletest4",
      "selected": null
    }
  ],
  "user_list": [
    {
      "account": "admin.testuser2",
      "comment": "",
      "id": "admin.testuser2",
      "is_transfer": true,
      "password": null,
      "privileges": null,
      "roles": [
        "admin.clusterAdmin"
      ],
      "selected": null
    },
    {
      "account": "admin.test_inc_admin_mgo",
      "comment": "",
      "id": "admin.test_inc_admin_mgo",
      "is_transfer": true,
      "password": null,
      "privileges": null,
      "roles": [
        "mgo.read",
        "admin.readAnyDatabase",
        "local.read"
      ],
      "selected": null
    },
    {
      "account": "fastunit.test_full_fastunit_noread",
      "comment": "",
      "id": "fastunit.test_full_fastunit_noread",
      "is_transfer": true,
      "password": null,
      "privileges": null,
      "roles": [
        "admin.readAnyDatabase"
      ],
      "selected": null
    },
    {
      "account": "admin.test_full",
      "comment": "",
      "id": "admin.test_full",
      "is_transfer": true,
      "password": null,
      "privileges": null,
      "roles": [
        "fastunit.read",
        "admin.readAnyDatabase"
      ],
      "selected": null
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
