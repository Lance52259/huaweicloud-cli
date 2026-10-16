# KeystoneShowPermission

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to query permission details.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/roles/{{role_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --role_id
    required    string    path    Permission ID. For details about how to obtain a permission ID, see [Obtaining a Permission Name and ID](https://support.huaweicloud.com/en-us/api-iam/iam_10_0001.html).
```

## Examples

```bash
hcloud IAM KeystoneShowPermission/v3 --cli-profile=profileName --role_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  role.domain_id
    string    ID of the account to which the permission belongs.
  role.flag
    string    If this parameter is set to fine_grained, the permission is a system-defined policy.
  role.description_cn
    string    Description of the permission in Chinese.
  role.catalog
    string    Service catalog of the permission.
  role.name
    string    Permission name. This parameter is carried in the token of a user, allowing the system to determine whether the user has permissions to access a specific cloud service.
  role.description
    string    Description of the permission.
  role.links.self
    string    Resource link.
  role.links.previous
    string    Previous resource link.
  role.links.next
    string    Next resource link.
  role.id
    string    Permission ID.
  role.display_name
    string    Display name of the permission.
  role.type
    string    Display mode of the permission.
     > - AX: Account level.
    
     > - XA: Project level.
    
     > - AA: Both the account level and project level.
    
     > - XX: Neither the account level nor project level.
    
     > - The display mode of a custom policy can only be AX or XA. A custom policy must be displayed at either of the two levels.
  role.policy.Depends.[N].catalog
    string    Service catalog of the permission.
  role.policy.Depends.[N].display_name
    string    Display name of the permission.
  role.policy.Statement.[N].Action.[N]
    array<string>    Specific operation permission on a resource. A maximum of 100 actions are allowed.
     > - The value format is "Service name:Resource type:Operation", for example, vpc:ports:create.
    
     > - Service name: indicates the product name, such as ecs, evs, or vpc. Only lowercase letters are allowed.
     Resource types and operations are not case-sensitive. You can use an asterisk (*) to represent all operations.
     > - In the case of a custom policy for agencies, this parameter should be set to ``` "Action": ["iam:agencies:assume"]```.
  role.policy.Statement.[N].Effect
    string    Effect of the permission. The value can be Allow or Deny. If both Allow and Deny statements are found in a policy, the authentication starts from the Deny statements.
  role.policy.Statement.[N].Condition
    object    Conditions for the permission to take effect. A maximum of 10 conditions are allowed.
  role.policy.Statement.[N].Resource
    object    Cloud resource. The array can contain a maximum of 10 resource strings, and each string cannot exceed 128 characters.
     > - Format: <service-name>:<region>:<account-id>:<resource-type>:<resource-path>. Asterisks are allowed. For example, "obs:*:*:bucket:*".
    
     > - The region segment can be * or a region accessible to the user. The specified resource must belong to the corresponding service that actually exists.
     > - In the case of a custom policy for agencies, this parameter should be set to ```"Resource": {"uri":["/iam/agencies/07805acaba800fdd4fbdc00b8f888c7c"]}```。
  role.policy.Version
    string    Policy version.
     > - 1.0: System-defined role. Only a limited number of service-level roles are provided for authorization.
     > - 1.1: Policy. A policy defines the permissions required to perform operations on a specific cloud resource under certain conditions.
  role.updated_time
    string    Time when the permission was last updated.
  role.created_time
    string    Time when the permission was created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "role": {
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
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
