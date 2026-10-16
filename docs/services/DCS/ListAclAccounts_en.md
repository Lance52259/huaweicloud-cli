# ListAclAccounts

This API is used to query the ACL account list.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/accounts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud DCS ListAclAccounts --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  accounts.[N].account_id
    string    Account ID.
  accounts.[N].account_name
    string    Account name.
  accounts.[N].account_type
    string    Account type.
  accounts.[N].instance_id
    string    ID of the instance to which the account belongs.
  accounts.[N].status
    string    ACL account status.
     The value can be:
     - **CREATING**: The account is being created.
     - **AVAILABLE**: The account is available.
     - **CREATEFAILED**: The account fails to be created.
     - **DELETED**: The account has been deleted.
     - **DELETEFAILED**: The account fails to be deleted.
     - **DELETING**: The account is being deleted.
     - **UPDATING**: The account is being updated.
     - **ERROR**: The account is abnormal.
  accounts.[N].account_role
    string    Account permissions.
  accounts.[N].description
    string    Account description.
  accounts.[N].error_code
    string    Error code. This parameter is not used currently and is set to null.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "accounts": [
    {
      "account_id": "cb067c67-f08b-4024-af14-f78b58b76a44",
      "account_name": "roUser",
      "account_role": "read",
      "account_type": "normal",
      "description": "this is a read-only account",
      "error_code": null,
      "instance_id": "10fda556-51c3-4cfa-ab6f-37667428da6e",
      "status": "available"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4964",
  "error_msg": "Failed to query acl list."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
