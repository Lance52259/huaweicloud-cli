# KeystoneListDomainPermissionsForGroup

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to query the permissions of a user group for the global service project.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/domains/{{domain_id}}/groups/{{group_id}}/roles`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID. For details about how to obtain the account ID, see [Obtaining the Account ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --group_id
    required    string    path    User group ID. For details about how to obtain a user group ID, see [Obtaining a User Group ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

```bash
hcloud IAM KeystoneListDomainPermissionsForGroup/v3 --cli-profile=profileName --domain_id=value --group_id=value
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
  roles.[N].domain_id
    string    ID of the account to which the permission belongs.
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
    "self": "https://iam.myhuaweicloud.com/v3/domains/d78cbac186b744899480f25bd022f468/groups/077d71374b8025173f61c003ea0a11ac/roles"
  },
  "roles": [
    {
      "catalog": "CDN",
      "description": "Allow Query Domains",
      "description_cn": "查询域名信息",
      "display_name": "CDN Domain Viewer",
      "domain_id": null,
      "flag": "fine_grained",
      "id": "db4259cce0ce47c9903dfdc195eb453b",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.myhuaweicloud.com/v3/roles/db4259cce0ce47c9903dfdc195eb453b"
      },
      "name": "system_all_11",
      "policy": {
        "Statement": [
          {
            "Action": [
              "cdn:configuration:queryDomains",
              "cdn:configuration:queryOriginServerInfo",
              "cdn:configuration:queryOriginConfInfo",
              "cdn:configuration:queryHttpsConf",
              "cdn:configuration:queryCacheRule",
              "cdn:configuration:queryReferConf",
              "cdn:configuration:queryChargeMode",
              "cdn:configuration:queryCacheHistoryTask",
              "cdn:configuration:queryIpAcl",
              "cdn:configuration:queryResponseHeaderList"
            ],
            "Effect": "Allow"
          }
        ],
        "Version": "1.1"
      },
      "type": "AX"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
