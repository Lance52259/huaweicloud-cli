# UpdateAgencyCustomPolicy

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to modify a custom policy for agencies.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `PATCH 01 /v3.0/OS-ROLE/roles/{{role_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --role_id
    required    string    path    Custom policy ID. For details about how to obtain a custom policy ID, see [Custom Policy ID](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=IAM&api=ListCustomPolicies).
  --role.description
    required    string    body    Description of the custom policy.
  --role.display_name
    required    string    body    Display name of the custom policy.
  --role.policy.Statement.[N].Action.[N]
    required    array<string>    body    An action item is a specific operation permission on a resource.
     > - In the case of a custom policy for agencies, this parameter should be set to ``` "Action": ["iam:agencies:assume"]```.
  --role.policy.Statement.[N].Effect
    required    string    body    Effect of the permission. The value can be Allow or Deny. If both Allow and Deny statements are found in a policy, the authentication starts from the Deny statements.
  --role.policy.Version
    required    string    body    Policy version. When creating a custom policy, set this parameter to 1.1.
     > - 1.0: System-defined role. Only a limited number of service-level roles are provided for authorization.
     > - 1.1: Policy. A policy defines the permissions required to perform operations on a specific cloud resource under certain conditions.
  --role.type
    required    string    body    Display mode.
     > - AX: Account level.
    
     > - XA: Project level.
    
     > - The display mode of a custom policy can only be AX or XA. A custom policy must be displayed at either of the two levels.
  --role.description_cn
    optional    string    body    Description of the custom policy in Chinese.
  --role.policy.Statement.[N].Resource.uri.[N]
    optional    array<string>    body    URI of a delegated resource. Format: /iam/agencies/delegation ID. For example:
     ```
     "uri": ["/iam/agencies/07805acaba800fdd4fbdc00b8f888c7c"]
     ```
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM UpdateAgencyCustomPolicy/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM UpdateAgencyCustomPolicy/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "role": {
      "description": "IAMDescription",
      "description_cn": "中文描述",
      "display_name": "IAMPolicy",
      "policy": {
        "Statement": [
          {
            "Action": [
              {}
            ],
            "Effect": "Allow",
            "Resource": {
              "uri": [
                {}
              ]
            }
          }
        ],
        "Version": "1.1"
      },
      "type": "AX"
    }
  },
  "path": {
    "role_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM UpdateAgencyCustomPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  role.catalog
    string    Service catalog.
  role.display_name
    string    Display name of the custom policy.
  role.description
    string    Description of the custom policy.
  role.links.self
    string    Resource link.
  role.policy.Version
    string    Policy version. When creating a custom policy, set this parameter to 1.1.
     > - 1.0: System-defined role. Only a limited number of service-level roles are provided for authorization.
     > - 1.1: Policy. A policy defines the permissions required to perform operations on a specific cloud resource under certain conditions.
  role.policy.Statement.[N].Action.[N]
    array<string>    An action item is a specific operation permission on a resource.
     > - In the case of a custom policy for agencies, this parameter should be set to ``` "Action": ["iam:agencies:assume"]```.
  role.policy.Statement.[N].Effect
    string    Effect of the permission. The value can be Allow or Deny. If both Allow and Deny statements are found in a policy, the authentication starts from the Deny statements.
  role.policy.Statement.[N].Resource.uri.[N]
    array<string>    URI of a delegated resource. Format: /iam/agencies/delegation ID. For example:
     ```
     "uri": ["/iam/agencies/07805acaba800fdd4fbdc00b8f888c7c"]
     ```
  role.description_cn
    string    Description of the custom policy in Chinese.
  role.domain_id
    string    Account ID.
  role.type
    string    Display mode.
     > - AX: Account level.
    
     > - XA: Project level.
    
     > - The display mode of a custom policy can only be AX or XA. A custom policy must be displayed at either of the two levels.
  role.id
    string    Custom policy ID.
  role.name
    string    Name of the custom policy.
  role.updated_time
    string    Time when the custom policy was last updated.
  role.created_time
    string    Time when the custom policy was created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "role": {
    "catalog": "CUSTOMED",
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
    "type": "AX"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
