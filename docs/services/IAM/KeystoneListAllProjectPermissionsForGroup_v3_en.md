# KeystoneListAllProjectPermissionsForGroup

This API is provided for the administrator to query all permissions that have been assigned to a user group.The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/OS-INHERIT/domains/{{domain_id}}/groups/{{group_id}}/roles/inherited_to_projects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Tenant ID. For details about how to obtain a tenant ID, see [Obtaining a Project Name and ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --group_id
    required    string    path    User group ID. For details about how to obtain a user group ID, see [Obtaining a User Group ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

```bash
hcloud IAM KeystoneListAllProjectPermissionsForGroup/v3 --cli-profile=profileName --domain_id=value --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  links.self
    string    Resource link.
  links.previous
    string    Previous resource link.
  links.next
    string    Next resource link.
  roles.[N].flag
    string    If this parameter is set to fine_grained, the permission is a system-defined policy.
  roles.[N].description_cn
    string    Description of the permission in Chinese.
  roles.[N].catalog
    string    Service catalog of the permission.
  roles.[N].name
    string    Permission name. This parameter is carried in the token of a user, allowing the system to determine whether the user has permissions to access a specific cloud service.
  roles.[N].description
    string    Description of the permission.
  roles.[N].links.self
    string    Resource link.
  roles.[N].links.previous
    string    Previous resource link.
  roles.[N].links.next
    string    Next resource link.
  roles.[N].id
    string    Permission ID.
  roles.[N].display_name
    string    Display name of the permission.
  roles.[N].type
    string    Display mode of the permission.
     > - AX: Account level.
    
     > - XA: Project level.
    
     > - AA: Both the account level and project level.
    
     > - XX: Neither the account level nor project level.
    
     > - The display mode of a custom policy can only be AX or XA. A custom policy must be displayed at either of the two levels.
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
  roles.[N].updated_time
    string    Time when the permission was last updated.
  roles.[N].created_time
    string    Time when the permission was created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.huaweicloud.com/v3/roles"
  },
  "roles": [
    {
      "catalog": "VulnScan",
      "description": "Vulnerability Scan Service administrator of tasks and reports.",
      "description_cn": "漏洞扫描服务（VSS）管理员，拥有该服务下的所有权限",
      "display_name": "VSS Administrator",
      "domain_id": null,
      "id": "0af84c1502f447fa9c2fa18083fbb87e",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.myhuaweicloud.com/v3/roles/0af84c1502f447fa9c2fa18083fbb87e"
      },
      "name": "wscn_adm",
      "policy": {
        "Depends": [
          {
            "catalog": "BASE",
            "display_name": "Server Administrator"
          },
          {
            "catalog": "BASE",
            "display_name": "Tenant Guest"
          }
        ],
        "Statement": [
          {
            "Action": [
              "WebScan:*:*"
            ],
            "Effect": "Allow"
          }
        ],
        "Version": "1.0"
      },
      "type": "XA"
    },
    {
      "catalog": "CSE",
      "description": "All permissions of CSE service.",
      "description_cn": "微服务引擎服务管理员权限",
      "display_name": "CSE Admin",
      "domain_id": null,
      "flag": "fine_grained",
      "id": "0b5ea44ebdc64a24a9c372b2317f7e39",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.myhuaweicloud.com/v3/roles/0b5ea44ebdc64a24a9c372b2317f7e39"
      },
      "name": "system_all_34",
      "policy": {
        "Statement": [
          {
            "Action": [
              "cse:*:*",
              "ecs:*:*",
              "evs:*:*",
              "vpc:*:*"
            ],
            "Effect": "Allow"
          }
        ],
        "Version": "1.1"
      },
      "type": "XA"
    }
  ]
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
### Error response example (HTTP 500)

```json
{
  "error_code": "IAM.0006",
  "error_msg": "An unexpected error prevented the server from fulfilling your request."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
