# ShowPrivileges

This API is used to query permission configuration details of a user or role. When you need to check whether user permission assignment complies with security policies, troubleshoot permission exceptions, audit permissions, or integrate systems, you can call this API as an administrator to obtain metadata such as associated roles, resource scopes, operation types, and effective status of permissions. Before calling this API, ensure that the target permission data exists in the system, you are authorized to view and manage permissions, and the permission management system is running properly. After this API is called, the system returns complete permission data (which can be displayed on multiple pages or filtered). There is no impact on the permission configurations or system status. If the permission data does not exist, you do not have sufficient permissions, or the service is abnormal, an error message (for example, "404 Not Found", "403 Forbidden", or "503 Service Unavailable") is returned.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/privileges/{{name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    path    **Definition**: Permission name.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ShowPrivileges --cli-profile=profileName --project_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  isPrivileged
    boolean    **Definition**: Whether the permission is granted.
    **Range**: N/A
  policies.[N].id
    string    **Definition**: Unique ID of the permission policy.
    **Range**: N/A
  policies.[N].name
    string    **Definition**: Permission policy name.
    **Range**: N/A
  policies.[N].type
    string    **Definition**: Permission policy type.
    **Range**: N/A
  policies.[N].policy.Version
    string    **Definition**: Permission policy version.
    **Range**: N/A
  policies.[N].policy.Statement.[N].Effect
    string    **Definition**: Effect of the permission policy.
    **Range**: N/A
  policies.[N].policy.Statement.[N].Action.[N]
    array<string>    **Definition**: Actions of the permission policy.
  policies.[N].policy.Statement.[N].Condition.StringEquals.modelarts:sfsPath.[N]
    array<string>    **Definition**: Conditions related to the SFS path in the permission policy.
  policies.[N].policy.Statement.[N].Condition.StringEquals.modelarts:sfsId.[N]
    array<string>    **Definition**: Conditions related to the SFS instance ID in the permission policy.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "isPrivileged": true,
  "policies": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
