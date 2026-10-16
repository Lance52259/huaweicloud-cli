# ListCustomPolicies

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to list all custom policies.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-ROLE/roles`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --page
    optional    integer    query    Page number for pagination query. The minimum value is 1. This parameter must be used together with per_page.
  --per_page
    optional    integer    query    Number of data records to be displayed on each page. The value ranges from 1 to 300. This parameter must be used together with page.
```

## Examples

```bash
hcloud IAM ListCustomPolicies/v3 --cli-profile=profileName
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
    string    Account ID.
  roles.[N].updated_time
    string    Time when the custom policy was last updated.
  roles.[N].created_time
    string    Time when the custom policy was created.
  roles.[N].description_cn
    string    Description of the custom policy in Chinese.
  roles.[N].catalog
    string    Service catalog.
  roles.[N].name
    string    Name of the custom policy.
  roles.[N].description
    string    Description of the custom policy.
  roles.[N].links.self
    string    Resource link.
  roles.[N].id
    string    Custom policy ID.
  roles.[N].display_name
    string    Display name of the custom policy.
  roles.[N].type
    string    Display mode.
     > - AX: Account level.
    
     > - XA: Project level.
    
     > - The display mode of a custom policy can only be AX or XA. A custom policy must be displayed at either of the two levels.
  roles.[N].policy.Version
    string    Policy version. When creating a custom policy, set this parameter to 1.1.
     > - 1.0: System-defined role. Only a limited number of service-level roles are provided for authorization.
     > - 1.1: Policy. A policy defines the permissions required to perform operations on a specific cloud resource under certain conditions.
  roles.[N].policy.Statement.[N].Action.[N]
    array<string>    Specific operation permission on a resource.
     > - The value format is "Service name:Resource type:Operation", for example, vpc:ports:create.
    
     > - Service name: indicates the product name, such as ecs, evs, or vpc. Only lowercase letters are allowed.
     Resource types and operations are not case-sensitive. You can use an asterisk (*) to represent all operations.
  roles.[N].policy.Statement.[N].Effect
    string    Effect of the permission. The value can be Allow or Deny. If both Allow and Deny statements are found in a policy, the authentication starts from the Deny statements.
  roles.[N].policy.Statement.[N].Condition.{*}.{*}.[N]
    array<string>    -
  roles.[N].policy.Statement.[N].Resource
    object    Cloud resource.
     > - Format: <service-name>:<region>:<account-id>:<resource-type>:<resource-path>. Asterisks are allowed. For example, "obs:*:*:bucket:*".
    
     > - The region segment can be * or a region accessible to the user. The specified resource must belong to the corresponding service that actually exists.
  total_number
    integer    Total number of custom policies returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.myhuaweicloud.com/v3/roles?domain_id=d78cbac186b744899480f25bd022f468"
  },
  "roles": [
    {
      "catalog": "CUSTOMED",
      "created_time": "1579229246886",
      "description": "IAMDescription",
      "description_cn": "中文描述",
      "display_name": "IAMCloudServicePolicy",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "id": "93879fd90f1046f69e6e0b31c94d2615",
      "links": {
        "self": "https://iam.myhuaweicloud.com/v3/roles/93879fd90f1046f69e6e0b31c94d2615"
      },
      "name": "custom_d78cbac186b744899480f25bd022f468_1",
      "policy": {
        "Statement": [
          {
            "Action": [
              "obs:bucket:GetBucketAcl"
            ],
            "Condition": {
              "StringStartWith": {
                "g:ProjectName": [
                  "cn-north-1"
                ]
              }
            },
            "Effect": "Allow",
            "Resource": [
              "obs:*:*:bucket:*"
            ]
          }
        ],
        "Version": "1.1"
      },
      "type": "AX",
      "updated_time": "1579229246886"
    },
    {
      "catalog": "CUSTOMED",
      "created_time": "1579229242358",
      "description": "IAMDescription",
      "description_cn": "中文描述",
      "display_name": "IAMAgencyPolicy",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "id": "f67224e84dc849ab954ce29fb4f47f8e",
      "links": {
        "self": "https://iam.myhuaweicloud.com/v3/roles/f67224e84dc849ab954ce29fb4f47f8e"
      },
      "name": "custom_d78cbac186b744899480f25bd022f468_0",
      "policy": {
        "Statement": [
          {
            "Action": [
              "iam:agencies:assume"
            ],
            "Effect": "Allow",
            "Resource": {
              "uri": [
                "/iam/agencies/07805acaba800fdd4fbdc00b8f888c7c"
              ]
            }
          }
        ],
        "Version": "1.1"
      },
      "type": "AX",
      "updated_time": "1579229242358"
    }
  ],
  "total_number": 300
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
