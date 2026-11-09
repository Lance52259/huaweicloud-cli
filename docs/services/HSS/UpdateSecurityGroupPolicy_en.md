# UpdateSecurityGroupPolicy

This API is used to update a security group policy (for the cloud native network model).

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/container-network/{{cluster_id}}/{{namespace}}/security-group-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Definition**
    Unique ID of the Kubernetes cluster, which is used to specify the cluster that the security group policy to be updated belongs to.
    **Constraints**
    Ensure that the cluster has been connected to HSS and that the account has the operation permission on the cluster.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens (-), and underscores (_).
    **Default Value**
    None
  --namespace
    required    string    path    **Definition**
    Namespace ID in the Kubernetes cluster, which is used to isolate security group policies in different namespaces.
    **Constraints**
    The namespace must exist in the specified cluster. Otherwise, an error will be returned, indicating that the resource does not exist.
    **Range**
    The value is a string of 1 to 63 characters, including letters, numbers, and hyphens (-), and cannot start or end with a hyphen (-).
    **Default Value**
    None
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --policy_id
    required    string    body    **Definition**
    Unique ID of the security group policy, which is used to specify the target security group policy to be updated.
    **Constraints**
    The policy must exist in the specified cluster and namespace. Otherwise, an error will be returned, indicating that the policy does not exist.
    **Range**
    The value contains 1 to 64 characters and can be in UUID format (32 hexadecimal characters, including four hyphens [-]).
    **Default Value**
    None
  --security_groups.[N].security_group_id
    required    string    body    **Definition**
    Unique ID of a security group in the cloud native network model, which is used to associate a specific security group with a policy.
    **Constraints**
    The security group must be in the same VPC network as the cluster. Otherwise, the association fails.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens (-), and underscores (_).
    **Default Value**
    None
  --policy_name
    optional    string    body    **Definition**
    Name of the security group policy, which is used to identify the policy purpose. The name can be changed during update.
    **Constraints**
    The name cannot contain special characters (example: @#$). You are advised to set a policy name that is unique in a namespace.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens (-), and underscores (_).
    **Default Value**
    None. Do not modify the policy name.
  --security_groups.[N].security_group_description
    optional    string    body    **Definition**
    Description of the security group, which is used to record the purpose and permission scope of the security group.
    **Constraints**
    The description cannot contain special characters such as HTML tags.
    **Range**
    The value can contain 0 to 256 characters, including Chinese characters, letters, numbers, common punctuations, and spaces.
    **Default Value**
    None. Do not modify the security group description. (If the original description is empty, keep it empty).
  --security_groups.[N].security_group_name
    optional    string    body    **Definition**
    Name of a security group.
    **Constraints**
    If this parameter is specified, its value must be the same as the name of the security group corresponding to security_group_id. Otherwise, the display may be abnormal. (Functions are not affected.)
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens (-), and underscores (_).
    **Default Value**
    None. By default, the system name corresponding to the security group ID is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS UpdateSecurityGroupPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UpdateSecurityGroupPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "policy_id": "07ffd721-1a1a-4e0a-9479-11e72f5049b0",
    "policy_name": "glz-test",
    "security_groups": [
      {
        "security_group_description": "Security group for test",
        "security_group_id": "6daf50f9-88d8-44f8-84d2-4426b255314a",
        "security_group_name": "gz-test"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "namespace": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS UpdateSecurityGroupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
