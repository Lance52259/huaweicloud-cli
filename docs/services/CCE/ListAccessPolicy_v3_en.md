# ListAccessPolicy

This API is used to obtain the access policy list.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /api/v3/access-policies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --cluster_id
    optional    string    query    **Definition**: 
    Cluster ID. Only actions related to the cluster are returned. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
```

## Examples

```bash
hcloud CCE ListAccessPolicy/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    **Definition**: 
    API type 
    **Constraints**: 
    The value cannot be changed. 
    **Range**: 
    N/A 
    **Default Value**: 
    List
  apiVersion
    string    **Definition**: 
    API version 
    **Constraints**: 
    The value cannot be changed. 
    **Range**: 
    N/A 
    **Default Value**: 
    v3
  accessPolicyList.[N].kind
    string    **Definition**: 
    API type 
    **Constraints**: 
    The value cannot be changed. 
    **Range**: 
    N/A 
    **Default Value**: 
    AccessPolicy
  accessPolicyList.[N].apiVersion
    string    **Definition**: 
    API version 
    **Constraints**: 
    The value cannot be changed. 
    **Range**: 
    N/A 
    **Default Value**: 
    v3
  accessPolicyList.[N].name
    string    **Definition**: 
    Access policy name 
    **Constraints**: 
    Enter 1 to 56 characters starting with a lowercase letter and not ending with a hyphen (-). Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  accessPolicyList.[N].policyId
    string    **Definition**: 
    Permission ID 
    **Constraints**: 
    The value is automatically generated and cannot be changed. 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  accessPolicyList.[N].clusters.[N]
    array<string>    **Definition**: 
    List of cluster IDs. Wildcards (\*) are allowed, which indicate all clusters. 
    **Constraints**: 
    A maximum of 200 clusters can be authorized at a time. 
    **Range**: 
    \[**\***\] or cluster ID list 
    **Default Value**: 
    N/A
  accessPolicyList.[N].accessScope.namespaces.[N]
    array<string>    **Definition** 
    List of cluster namespaces. Wildcards (\*) are allowed to indicate all namespaces. If different clusters are selected, the namespace list can be a collection of multiple clusters. When RBAC authorization is used, CCE automatically checks whether the namespaces exist in the clusters. 
    **Constraints** 
    A maximum of 500 namespaces can be authorized at a time. 
    **Range** 
    \[**\***\] or cluster namespace list 
    **Default Value** 
    N/A
  accessPolicyList.[N].policyType
    string    **Definition** 
    Permission type 
    **Constraints** 
    N/A 
    **Range** 
    - **CCEClusterAdminPolicy**: Administrator permissions, including read and write permissions on all resources in all namespaces. 
    - **CCEAdminPolicy**: O&M permissions, including read and write permissions on most resources in all namespaces, and read-only permissions on nodes, storage volumes, namespaces, and quota management. 
    - **CCEEditPolicy**: Developer permissions, including read and write permissions on most resources in all or selected namespaces. If this kind of permissions is configured for all namespaces, its capability is the same as the O&M permissions. 
    - **CCEViewPolicy**: read-only permissions on most resources in all or selected namespaces. 
    
    **Default Value**
    N/A
  accessPolicyList.[N].principal.type
    string    **Definition**: 
    Type of the authorization object 
    **Constraints**: 
    N/A 
    **Range**: 
    - **user**: user 
    - **group**: user group 
    - **agency**: agency account 
    
    **Default Value**: 
    N/A
  accessPolicyList.[N].principal.ids.[N]
    array<string>    **Definition**: 
    List of IDs of authorized objects. Enter the IDs based on the object type, user, user group, and agency account. 
    **Constraints**: 
    A maximum of 500 users or user groups can be authorized at a time. 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  accessPolicyList.[N].createTime
    string    **Definition**: 
    Creation time 
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  accessPolicyList.[N].updateTime
    string    **Definition**: 
    Update time 
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
"kind: List\napiVersion: v3\naccessPolicyList:\n  - kind: AccessPolicy\n    apiVersion: v3\n    name: test-access-policy\n    policyId: 402358e8-2e3a-4531-bae7-fe9cba14d0d1\n    clusters:\n      - \"*\"\n    accessScope:\n      namespaces:\n        - \"*\"\n    policy: CCEAdminPolicy\n    principal:\n      type: user\n      ids:\n        - '069fcc2116c347b89869eae3cdxxxxxx1'\n        - '069fcc2116c347b89869eae3cdxxxxxx2'\n    createTime: ''\n    updateTime: ''"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
