# ShowCustomPolicy

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to query the details of a specified custom policy.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-ROLE/roles/{{role_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --role_id
    required    string    path    Custom policy ID. For details about how to obtain a custom policy ID, see [Custom Policy ID](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=IAM&api=ListCustomPolicies).
```

## Examples

```bash
hcloud IAM ShowCustomPolicy/v3 --cli-profile=profileName --role_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  role.domain_id
    string    Account ID.
  role.references
    integer    Number of references.
  role.updated_time
    string    Time when the custom policy was last updated.
  role.created_time
    string    Time when the custom policy was created.
  role.description_cn
    string    Description of the custom policy in Chinese.
  role.catalog
    string    Service catalog.
  role.name
    string    Name of the custom policy.
  role.description
    string    Description of the custom policy.
  role.links.self
    string    Resource link.
  role.id
    string    Custom policy ID.
  role.display_name
    string    Display name of the custom policy.
  role.type
    string    Display mode.
     > - AX: Account level.
    
     > - XA: Project level.
    
     > - The display mode of a custom policy can only be AX or XA. A custom policy must be displayed at either of the two levels.
  role.policy.Version
    string    Policy version. When creating a custom policy, set this parameter to 1.1.
     > - 1.0: System-defined role. Only a limited number of service-level roles are provided for authorization.
     > - 1.1: Policy. A policy defines the permissions required to perform operations on a specific cloud resource under certain conditions.
  role.policy.Statement.[N].Action.[N]
    array<string>    Specific operation permission on a resource.
     > - The value format is "Service name:Resource type:Operation", for example, vpc:ports:create.
    
     > - Service name: indicates the product name, such as ecs, evs, or vpc. Only lowercase letters are allowed.
     Resource types and operations are not case-sensitive. You can use an asterisk (*) to represent all operations.
  role.policy.Statement.[N].Effect
    string    Effect of the permission. The value can be Allow or Deny. If both Allow and Deny statements are found in a policy, the authentication starts from the Deny statements.
  role.policy.Statement.[N].Condition.{*}.{*}.[N]
    array<string>    -
  role.policy.Statement.[N].Resource
    object    Cloud resource.
     > - Format: <service-name>:<region>:<account-id>:<resource-type>:<resource-path>. Asterisks are allowed. For example, "obs:*:*:bucket:*".
    
     > - The region segment can be * or a region accessible to the user. The specified resource must belong to the corresponding service that actually exists.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "role": {
    "catalog": "CUSTOMED",
    "description": "IAMDescription",
    "description_cn": "中文描述",
    "display_name": "IAMCloudServicePolicy",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "id": "a24a71dcc41f4da989c2a1c900b52d1a",
    "links": {
      "self": "https://iam.myhuaweicloud.com/v3/roles/a24a71dcc41f4da989c2a1c900b52d1a"
    },
    "name": "custom_d78cbac186b744899480f25bd022f468_11",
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
    "references": 0,
    "type": "AX"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
