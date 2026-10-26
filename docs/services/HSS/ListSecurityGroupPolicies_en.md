# ListSecurityGroupPolicies

This API is used to query the security group policies configured for a cluster in cloud native network mode 2.0.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container-network/{{cluster_id}}/security-group-policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListSecurityGroupPolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListSecurityGroupPolicies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListSecurityGroupPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of records
  data_list.[N].policy_id
    string    Policy ID.
  data_list.[N].policy_name
    string    Policy Name
  data_list.[N].pod_selector
    string    Selector
  data_list.[N].security_groups.[N].security_group_id
    string    **Definition**
    Unique ID of a security group in the cloud native network model, which is used to associate a specific security group with a policy.
    **Constraints**
    The security group must be in the same VPC network as the cluster. Otherwise, the association fails.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens (-), and underscores (_).
    **Default Value**
    None
  data_list.[N].security_groups.[N].security_group_name
    string    **Definition**
    Name of a security group.
    **Constraints**
    If this parameter is specified, its value must be the same as the name of the security group corresponding to security_group_id. Otherwise, the display may be abnormal. (Functions are not affected.)
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens (-), and underscores (_).
    **Default Value**
    None. By default, the system name corresponding to the security group ID is used.
  data_list.[N].security_groups.[N].security_group_description
    string    **Definition**
    Description of the security group, which is used to record the purpose and permission scope of the security group.
    **Constraints**
    The description cannot contain special characters such as HTML tags.
    **Range**
    The value can contain 0 to 256 characters, including Chinese characters, letters, numbers, common punctuations, and spaces.
    **Default Value**
    None. Do not modify the security group description. (If the original description is empty, keep it empty).
  data_list.[N].workload_id
    string    Workload ID
  data_list.[N].workload_name
    string    Workload name
  data_list.[N].workload_type
    string    **Definition**
    Workload type.
    **Range**
      - **deployments**: deployment
      - **statefulsets**: StatefulSet
      - **daemonsets**: DaemonSet
  data_list.[N].namespace_id
    string    Namespace ID.
  data_list.[N].namespace
    string    Namespaces
  data_list.[N].create_time
    string    Created At
  data_list.[N].policy_content
    string    YAML policy content
  last_update_time
    integer    Latest data synchronization time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "create_time": "1710332874658",
      "namespace": "monitoring",
      "namespace_id": "dd12895a-fda4-45fb-815f-044f410f75de",
      "pod_selector": "{\"app\":\"log-agent-log-operator\",\"release\":\"cceaddon-log-agent\"}",
      "policy_content": "{\"apiVersion\":\"crd.yangtse.cni/v1\",\"kind\":\"SecurityGroup\",\"metadata\":{\"generation\":1,\"finalizers\":[\"yangtse.io/security-group-cleanup\"],\"uid\":\"07ffd721-1a1a-4e0a-9479-11e72f5049b0\",\"managedFields\":[{\"apiVersion\":\"crd.yangtse.cni/v1\",\"fieldsV1\":{\"f:metadata\":{\"f:labels\":{\"f:app\":{},\".\":{}}},\"f:spec\":{\"f:podSelector\":{\"f:matchLabels\":{\"f:app\":{},\"f:release\":{},\".\":{}},\".\":{}},\"f:securityGroups\":{},\".\":{}}},\"manager\":\"cfe-apiserver\",\"time\":\"2024-03-08T09:23:43Z\",\"operation\":\"Update\",\"fieldsType\":\"FieldsV1\"},{\"apiVersion\":\"crd.yangtse.cni/v1\",\"fieldsV1\":{\"f:metadata\":{\"f:finalizers\":{\"v:\\\"yangtse.io/security-group-cleanup\\\"\":{},\".\":{}}}},\"manager\":\"controller\",\"time\":\"2024-03-08T09:23:43Z\",\"operation\":\"Update\",\"fieldsType\":\"FieldsV1\"}],\"resourceVersion\":\"10362662\",\"creationTimestamp\":\"2024-03-08T09:23:43Z\",\"name\":\"glz-test\",\"namespace\":\"monitoring\",\"labels\":{\"app\":\"log-agent-log-operator\"}},\"spec\":{\"podSelector\":{\"matchLabels\":{\"app\":\"log-agent-log-operator\",\"release\":\"cceaddon-log-agent\"}},\"securityGroups\":[{\"id\":\"6daf50f9-88d8-44f8-84d2-4426b255315a\"}]}}",
      "policy_id": "07ffd721-1a1a-4e0a-9479-11e72f5049b0",
      "policy_name": "gz-test",
      "security_groups": [
        {
          "security_group_description": "Security group for test",
          "security_group_id": "6daf50f9-88d8-44f8-84d2-4426b255314a",
          "security_group_name": "gz-test"
        }
      ],
      "workload_id": "3d30ed8a-5534-4b41-9977-dbd83aa22b34",
      "workload_name": "log-agent-log-operato",
      "workload_type": "deployments"
    }
  ],
  "last_update_time": 1743644574000,
  "total_num": 20
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
