# BatchUpdateUser

This API is used to set the users and roles to be migrated in batches.

- Service: DRS (DRS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/jobs/batch-update-user`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].is_migrate_user
    required    boolean    body    Whether to migrate users.
  --jobs.[N].is_set_password
    required    boolean    body    Whether to set a password.
  --jobs.[N].job_id
    required    string    body    Task ID.
  --jobs.[N].is_sync_object_privilege
    optional    boolean    body    Whether to synchronize permissions. If this parameter is not set, the default value is false. This parameter is used for PostgreSQL synchronization.
  --jobs.[N].list.[N].account
    optional    string    body    User.
  --jobs.[N].list.[N].comment
    optional    string    body    Description.
  --jobs.[N].list.[N].id
    optional    string    body    User account ID.
  --jobs.[N].list.[N].is_set_password
    optional    boolean    body    Whether to reset the password.
  --jobs.[N].list.[N].is_transfer
    optional    boolean    body    Migration.
  --jobs.[N].list.[N].password
    optional    string    body    Password.
  --jobs.[N].list.[N].privileges.[N]
    optional    array<string>    body    Permissions.
  --jobs.[N].list.[N].roles.[N]
    optional    array<string>    body    Role.
  --jobs.[N].list.[N].selected
    optional    boolean    body    Whether to select.
  --jobs.[N].password
    optional    string    body    Global password.
  --jobs.[N].user_roles.[N].comment
    optional    string    body    Note.
  --jobs.[N].user_roles.[N].inherits_roles.[N]
    optional    array<string>    body    Inherited roles.
  --jobs.[N].user_roles.[N].is_transfer
    optional    boolean    body    Whether migration is supported.
  --jobs.[N].user_roles.[N].privileges
    optional    string    body    Permission.
  --jobs.[N].user_roles.[N].role
    optional    string    body    Role.
  --jobs.[N].user_roles.[N].selected
    optional    boolean    body    Whether to select.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchUpdateUser/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchUpdateUser/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {
        "is_migrate_user": true,
        "is_set_password": true,
        "is_sync_object_privilege": true,
        "job_id": "string",
        "list": [
          {
            "account": "string",
            "comment": "string",
            "id": "string",
            "is_set_password": true,
            "is_transfer": true,
            "password": "string",
            "privileges": [
              {}
            ],
            "roles": [
              {}
            ],
            "selected": true
          }
        ],
        "password": "string",
        "user_roles": [
          {
            "comment": "string",
            "inherits_roles": [
              {}
            ],
            "is_transfer": true,
            "privileges": "string",
            "role": "string",
            "selected": true
          }
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchUpdateUser/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  all_counts
    integer    Total number.
  results.[N].job_id
    string    Task ID.
  results.[N].is_global_password
    string    Whether to use the global password.
  results.[N].message
    string    Error code.
  results.[N].user_list.[N].id
    string    Account ID.
  results.[N].user_list.[N].account
    string    Account.
  results.[N].user_list.[N].comment
    string    Note.
  results.[N].user_list.[N].is_transfer
    boolean    Whether to support migration.
  results.[N].user_list.[N].privileges
    string    Permission.
  results.[N].user_list.[N].password
    string    Password.
  results.[N].user_list.[N].roles.[N]
    array<string>    Role of the account.
  results.[N].user_list.[N].selected
    boolean    Whether to select.
  results.[N].user_list.[N].no_privileges
    string    User permissions that cannot be synchronized.
  results.[N].user_list.[N].parent_account
    string    Parent account.
  results.[N].user_list.[N].no_parent_account
    string    The parent user whose parent-child relationship cannot be synchronized.
  results.[N].roles_list.[N].role
    string    Role.
  results.[N].roles_list.[N].comment
    string    Note.
  results.[N].roles_list.[N].is_transfer
    boolean    Whether migration is supported.
  results.[N].roles_list.[N].privileges
    string    Roles permissions.
  results.[N].roles_list.[N].inherits_roles.[N]
    array<string>    Inherited role.
  results.[N].roles_list.[N].selected
    boolean    Whether to select.
  results.[N].is_success
    boolean    Whether the operation succeeded
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "all_counts": 1,
  "results": [
    {
      "is_success": true,
      "job_id": "71604be1-f441-42f1-a09f-c5a52f0djb15"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
