# KeystoneListPermissions

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to list all permissions.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/roles`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --catalog
    optional    string    query    Service catalog of the permission. It corresponds to the catalog field in policies. You can set this parameter to query system-defined policies and custom policies.
  --display_name
    optional    string    query    Permission name. If you set this parameter to Administrator, all administrator permissions that meet the conditions will be returned.
  --domain_id
    optional    string    query    Account ID. For details about how to obtain the account ID, see [Obtaining the Account ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
     > - If this parameter is specified, only custom policies of the account will be returned.
    
     > - If this parameter is not specified, all system permissions (including system-defined policies and roles) will be returned.
  --name
    optional    string    query    Permission name for internal use. For example, ccs_user is the internal name of the CCS User role for Cloud Catalog Service (CCS). It is recommended that the display_name parameter rather than the name parameter be transferred.
  --page
    optional    integer    query    Page number for pagination query. The minimum value is 1. This parameter must be used together with per_page. You can use this parameter when you set domain_id to query custom policies.
  --per_page
    optional    integer    query    Number of data records to be displayed on each page. The value ranges from 1 to 300, and the default value is 300. This parameter must be used together with page. A maximum of 300 permissions will be displayed on each page if the page and per_page parameters are not transferred.
  --permission_type
    optional    string    query    System permission type. This parameter is valid only when domain_id is left blank.
     > - policy: system-defined policy
    
     > - role: system-defined role
  --type
    optional    string    query    Display mode of the permission. The options include domain, project, and all. The value domain means returning all permissions of the AA and AX levels; project means returning all permissions of the AA and XA levels; all means returning permissions of the AA, AX, and XA permissions.
     > - AX: Account level.
    
     > - XA: Project level.
    
     > - AA: Both the account level and project level.
    
     > - XX: Neither the account level nor project level.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM KeystoneListPermissions/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM KeystoneListPermissions/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "catalog": "value",
    "display_name": "value",
    "domain_id": "value",
    "name": "value",
    "page": 1,
    "per_page": 1,
    "permission_type": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM KeystoneListPermissions/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  total_number
    integer    Total number of custom policies. This parameter is returned only when domain_id is specified in the request.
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
  ],
  "total_number": 300
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
