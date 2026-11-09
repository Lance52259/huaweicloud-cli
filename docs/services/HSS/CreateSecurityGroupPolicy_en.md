# CreateSecurityGroupPolicy

This API is used to create a security group policy (for the cloud native network model).

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/container-network/{{cluster_id}}/{{namespace}}/security-group-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --namespace
    required    string    path    Namespaces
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
  --policy_name
    required    string    body    Policy Name
  --security_groups.[N].security_group_id
    required    string    body    **Definition**
    Unique ID of a security group in the cloud native network model, which is used to associate a specific security group with a policy.
    **Constraints**
    The security group must be in the same VPC network as the cluster. Otherwise, the association fails.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens (-), and underscores (_).
    **Default Value**
    None
  --workload_id
    required    string    body    Workload ID
  --workload_name
    required    string    body    Workload name
  --workload_type
    required    string    body    **Definition**
    Workload type.
    **Range**
      - **deployments**: deployment
      - **statefulsets**: StatefulSet
      - **daemonsets**: DaemonSet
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

Run `hcloud HSS CreateSecurityGroupPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateSecurityGroupPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "policy_name": "glz-test",
    "security_groups": [
      {
        "security_group_description": "Security group for test",
        "security_group_id": "6daf50f9-88d8-44f8-84d2-4426b255314a",
        "security_group_name": "gz-test"
      }
    ],
    "workload_id": "3d30ed8a-5534-4b40-9977-dbd83aa22b35",
    "workload_name": "log-agent-log-operator",
    "workload_type": "deployments"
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
hcloud HSS CreateSecurityGroupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
