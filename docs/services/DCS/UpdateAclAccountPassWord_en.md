# UpdateAclAccountPassWord

This API is used to change the password of an ACL account.

- Service: DCS (DCS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/accounts/{{account_id}}/password/modify`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --account_id
    required    string    path    ACL account ID.
  --instance_id
    required    string    path    Instance ID.
  --new_password
    optional    string    body    New password.
     - Can be 8 to 64 characters long.
     - Cannot contain the username or reversed username.
     - Contains at least three of the following character types:
     - Lowercase letters
     - Uppercase letters
     - Digits
     - Special characters `~!@#$%^&*()-_=+\|{},<.>/?
  --old_password
    optional    string    body    Old password.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS UpdateAclAccountPassWord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS UpdateAclAccountPassWord --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "new_password": "string",
    "old_password": "string"
  },
  "path": {
    "account_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DCS UpdateAclAccountPassWord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  lock_time
    string    Lock duration. If the password authentication fails and the account is locked, the value of this parameter is not **null**.
  result
    string    Password change result:
     - **success**: Password is changed successfully.
     - **passwordFailed**: Password authentication failed.
     - -**locked**: The account has been locked.
     - **failed**: Password change failed.
  lock_time_left
    string    Remaining time before the account is unlocked. When the account is locked, the value of this parameter is not **null**.
  retry_times_left
    string    Number of remaining password attempts. If the password authentication fails, a response is returned and is not **null**.
  message
    string    Modification result description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "lock_time": "0",
  "lock_time_left": "0",
  "message": "Modify DCSInstance password success.",
  "result": "success",
  "retry_times_left": "5"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4961",
  "error_msg": "Acl account request param invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
