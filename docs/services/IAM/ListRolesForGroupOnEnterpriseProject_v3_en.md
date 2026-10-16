# ListRolesForGroupOnEnterpriseProject

This API is used to query the permissions of a user group associated with a specified enterprise project.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-PERMISSION/enterprise-projects/{{enterprise_project_id}}/groups/{{group_id}}/roles`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    required    string    path    ID of the enterprise project to be queried.
  --group_id
    required    string    path    User group to be queried.
```

## Examples

```bash
hcloud IAM ListRolesForGroupOnEnterpriseProject/v3 --cli-profile=profileName --enterprise_project_id=value --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  roles.[N].catalog
    string    Service catalog of the permission.
  roles.[N].display_name
    string    Display name of the permission.
  roles.[N].description
    string    Description of the permission in English.
  roles.[N].description_cn
    string    Description of the permission in Chinese.
  roles.[N].domain_id
    string    ID of the account to which the permission belongs.
  roles.[N].flag
    string    If this parameter is set to fine_grained, the permission is a system-defined policy.
  roles.[N].id
    string    Permission ID.
  roles.[N].name
    string    Permission name.
  roles.[N].policy.Depends.[N].catalog
    string    Service catalog of the permission.
  roles.[N].policy.Depends.[N].display_name
    string    Display name of the permission.
  roles.[N].policy.Statement.[N].Action.[N]
    array<string>    Specific operation permission on a resource. A maximum of 100 actions are allowed.
     > - The value format is "Service name:Resource type:Operation", for example, vpc:ports:create.
    
     > - Service name: indicates the product name, such as ecs, evs, or vpc. Only lowercase letters are allowed.
     Resource types and operations are not case-sensitive. You can use an asterisk (*) to represent all operations.
     > - In the case of a custom policy for agencies, this parameter should be set to ``` "Action": ["iam:agencies:assume"]```.
  roles.[N].policy.Statement.[N].Effect
    string    Effect of the permission. The value can be Allow or Deny. If both Allow and Deny statements are found in a policy, the authentication starts from the Deny statements.
  roles.[N].policy.Statement.[N].Condition
    object    Conditions for the permission to take effect. A maximum of 10 conditions are allowed.
  roles.[N].policy.Statement.[N].Resource
    object    Cloud resource. The array can contain a maximum of 10 resource strings, and each string cannot exceed 128 characters.
     > - Format: <service-name>:<region>:<account-id>:<resource-type>:<resource-path>. Asterisks are allowed. For example, "obs:*:*:bucket:*".
    
     > - The region segment can be * or a region accessible to the user. The specified resource must belong to the corresponding service that actually exists.
     > - In the case of a custom policy for agencies, this parameter should be set to ```"Resource": {"uri":["/iam/agencies/07805acaba800fdd4fbdc00b8f888c7c"]}```。
  roles.[N].policy.Version
    string    Policy version.
     > - 1.0: System-defined role. Only a limited number of service-level roles are provided for authorization.
     > - 1.1: Policy. A policy defines the permissions required to perform operations on a specific cloud resource under certain conditions.
  roles.[N].type
    string    Display mode of the permission.
     > - AX: Account level.
    
     > - XA: Project level.
    
     > - AA: Both the account level and project level.
    
     > - XX: Neither the account level nor project level.
    
     > - The display mode of a custom policy can only be AX or XA. A custom policy must be displayed at either of the two levels.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "roles": [
    {
      "catalog": "CUSTOMED",
      "description": "u81eau5b9au4e49u6743u9650",
      "description_cn": null,
      "display_name": "XpBdkPYCCx",
      "domain_id": "0456fd5a278033120f37c006683abf00",
      "flag": null,
      "id": "5d1b6256331f4fb494534bf2406986c6",
      "name": "custom_policy1",
      "policy": {
        "Statement": [
          {
            "Action": [
              "aaa:a*b:baa*"
            ],
            "Condition": null,
            "Effect": "deny",
            "Resource": null
          },
          {
            "Action": [
              "aaa:a*b:bab*"
            ],
            "Condition": null,
            "Effect": "Allow",
            "Resource": null
          }
        ],
        "Version": "1.1"
      },
      "type": "XA"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "IAM.0007",
  "error_msg": "Request parameter %(key)s is invalid."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "IAM.0001",
  "error_msg": "The request you have made requires authentication."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "IAM.0004",
  "error_msg": "Could not find domain: dd87a1a8-8602-45a8-8145-not-exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
