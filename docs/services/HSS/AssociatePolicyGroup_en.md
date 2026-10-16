# AssociatePolicyGroup

This API is used to deploy a policy group for servers with premium or container protection enabled.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/policy/deploy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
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
  --target_policy_group_id
    required    string    body    **Definition**
    ID of the policy group to be deployed.
    **Constraints**
    You need to query the ListPolicyGroup API. In the returned **data_list**, only the **group_id** whose **support_version** is **hss.version.premium** or **hss.version.container.enterprise** can be transferred.
    **Range**
    The value can contain 36 to 64 characters. Only letters, numbers, and hyphens (-) are allowed.
    **Default Value**
    N/A
  --deploy_type
    optional    string    body    **Definition**
    Type of the instance where the policy group needs to be deployed (reserved field).
    **Constraints**
    N/A
    **Range**
    - **host**
    - **pod**
    - **workload**
    - **cluster**
    **Default Value**
    host
  --host_id_list.[N]
    optional    array<string>    body    **Definition**
    IDs of servers, pods, workloads, and clusters for which premium or container protection is enabled and policy groups need to be deployed
    **Constraints**
    The ListHostStatus API needs to be queried. Only the **host_id** whose **version** in the returned **data_list** is **hss.version.premium** or **hss.version.container.enterprise** can be transferred.
    **Range**
    0 to 10,000 items are allowed.
    **Default Value**
    N/A
  --operate_all
    optional    boolean    body    **Definition**
    Whether to deploy policies on all servers, pods, workloads, or clusters. 
    **Constraints**
    N/A
    **Range**
    - **true**: Automatically filter the servers, pods, workloads, or clusters that meet the edition and OS requirements of the policy group, and deploy policies on them. In this case, you do not need to configure **host_id_list**.
    - **false**: The policies are only deployed on specified servers, pods, workloads, or clusters. In this case, you need to configure **host_id_list**.
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS AssociatePolicyGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS AssociatePolicyGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "deploy_type": "value",
    "host_id_list": [
      {}
    ],
    "operate_all": true,
    "target_policy_group_id": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS AssociatePolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
