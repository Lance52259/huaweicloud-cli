# UpdateAccessPolicy

This API is used to update an access policy.

- Service: CCE (CCE)
- API Version: v3
- Request: `PUT /api/v3/access-policies/{{policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --policy_id
    required    string    path    **Definition**: 
    Access policy ID. For details about how to obtain the access policy ID, see [Obtaining the Access Policy List](ListAccessPolicy.xml). 
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  --accessScope.namespaces.[N]
    required    array<string>    body    **Definition** 
    List of cluster namespaces. Wildcards (\*) are allowed to indicate all namespaces. If different clusters are selected, the namespace list can be a collection of multiple clusters. When RBAC authorization is used, CCE automatically checks whether the namespaces exist in the clusters. 
    **Constraints** 
    A maximum of 500 namespaces can be authorized at a time. 
    **Range** 
    \[**\***\] or cluster namespace list 
    **Default Value** 
    N/A
  --clusters.[N]
    required    array<string>    body    **Definition**: 
    List of cluster IDs. Wildcards (\*) are allowed, which indicate all clusters. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints**: 
    A maximum of 200 clusters can be authorized at a time. 
    **Range**: 
    \[**\***\] or cluster ID list 
    **Default Value**: 
    N/A
  --policyType
    required    string    body    **Definition** 
    Permission type. 
    **Constraints** 
    N/A 
    **Range** 
    - **CCEClusterAdminPolicy**: Administrator permissions, including read and write permissions on all resources in all namespaces. 
    - **CCEAdminPolicy**: O&M permissions, including read and write permissions on most resources in all namespaces and read-only permissions on nodes, storage volumes, namespaces, and quota management. 
    - **CCEEditPolicy**: Developer permissions, including read and write permissions on most resources in all or selected namespaces. If this kind of permissions is configured for all namespaces, its capability is the same as the O&M permissions. 
    - **CCEViewPolicy**: read-only permissions on most resources in all or selected namespaces. 
    
    **Default Value** 
    N/A
  --principal.ids.[N]
    required    array<string>    body    **Definition**: 
    List of IDs of authorized objects. Enter the IDs based on the object type, user, user group, and agency account. 
    **Constraints**: 
    A maximum of 500 users or user groups can be authorized at a time. 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  --principal.type
    required    string    body    **Definition**: 
    Type of the authorization object 
    **Constraints**: 
    N/A 
    **Range**: 
    - **user**: user 
    - **group**: user group 
    - **agency**: agency account 
    
    **Default Value**: 
    N/A
  --apiVersion
    optional    string    body    **Definition**: 
    API version 
    **Constraints**: 
    The value cannot be changed. 
    **Range**: 
    N/A 
    **Default Value**: 
    v3
  --kind
    optional    string    body    **Definition**: 
    API type 
    **Constraints**: 
    The value cannot be changed. 
    **Range**: 
    N/A 
    **Default Value**: 
    AccessPolicy
  --name
    optional    string    body    **Definition**: 
    Access policy name 
    **Constraints**: 
    Enter 1 to 56 characters starting with a lowercase letter and not ending with a hyphen (-). Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
```

## Examples

1. Run `hcloud CCE UpdateAccessPolicy/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE UpdateAccessPolicy/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "accessScope": {
      "namespaces": [
        {}
      ]
    },
    "apiVersion": "value",
    "clusters": [
      {}
    ],
    "kind": "value",
    "name": "value",
    "policyType": "value",
    "principal": {
      "ids": [
        {}
      ],
      "type": "value"
    }
  },
  "path": {
    "policy_id": "value"
  }
}
```

```bash
hcloud CCE UpdateAccessPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    AccessPolicy
  apiVersion
    string    **Definition**: 
    API version 
    **Constraints**: 
    The value cannot be changed. 
    **Range**: 
    N/A 
    **Default Value**: 
    v3
  name
    string    **Definition**: 
    Access policy name 
    **Constraints**: 
    Enter 1 to 56 characters starting with a lowercase letter and not ending with a hyphen (-). Only lowercase letters, digits, hyphens (-), and periods (.) are allowed. 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  policyId
    string    **Definition**: 
    Permission ID 
    **Constraints**: 
    The value is automatically generated and cannot be changed. 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  clusters.[N]
    array<string>    **Definition**: 
    List of cluster IDs. Wildcards (\*) are allowed, which indicate all clusters. 
    **Constraints**: 
    A maximum of 200 clusters can be authorized at a time. 
    **Range**: 
    \[**\***\] or cluster ID list 
    **Default Value**: 
    N/A
  accessScope.namespaces.[N]
    array<string>    **Definition** 
    List of cluster namespaces. Wildcards (\*) are allowed to indicate all namespaces. If different clusters are selected, the namespace list can be a collection of multiple clusters. When RBAC authorization is used, CCE automatically checks whether the namespaces exist in the clusters. 
    **Constraints** 
    A maximum of 500 namespaces can be authorized at a time. 
    **Range** 
    \[**\***\] or cluster namespace list 
    **Default Value** 
    N/A
  policyType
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
  principal.type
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
  principal.ids.[N]
    array<string>    **Definition**: 
    List of IDs of authorized objects. Enter the IDs based on the object type, user, user group, and agency account. 
    **Constraints**: 
    A maximum of 500 users or user groups can be authorized at a time. 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  createTime
    string    **Definition**: 
    Creation time 
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  updateTime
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
{
  "accessScope": {
    "namespaces": [
      "*"
    ]
  },
  "apiVersion": "v3",
  "clusters": [
    "*"
  ],
  "createTime": "",
  "kind": "AccessPolicy",
  "name": "test-access-policy",
  "policy": "CCEAdminPolicy",
  "policyId": "402358e8-2e3a-4531-bae7-fe9cba14d0d1",
  "principal": {
    "ids": [
      "069fcc2116c347b89869eae3cdxxxxxx1",
      "069fcc2116c347b89869eae3cdxxxxxx2"
    ],
    "type": "user"
  },
  "updateTime": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
