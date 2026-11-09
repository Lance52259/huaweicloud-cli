# AddComponent

This API is used to add components to a cluster.

- Service: MRS (MRS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/components`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
  --components_install_mode.[N].component
    required    string    body    Component name
  --components_install_mode.[N].node_groups.[N].assigned_roles.[N]
    required    array<string>    body    Role deployment information
    Definition of the role expression:
    - If the role is deployed on all nodes in the node group, use the expression {role name}, for example, DataNode.
    - If the role is deployed on a node with a specified index in the node group, use the expression {role name}:{index1},{index2}...,{indexN}, for example, NameNode:1,2. The index starts from 1.
    - If some roles support multi-instance deployment (that is, multiple instances with the same role are deployed on a node), use the expression {role name}[{instance count}], for example, EsNode[9]. In multi-instance deployment, you do not need to specify the role location. By default, multiple instances are deployed on all nodes in the node group.
    
    For details about the available roles, see [Roles and Components Supported by MRS](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0106.html)."
  --components_install_mode.[N].node_groups.[N].name
    required    string    body    Node group name
  --components_install_mode.[N].component_default_password
    optional    string    body    Password of the default user of the component. The password is used for man-machine connection of the ClickHouse component.
    - Must contain 8 to 32 characters.
    - Cannot be the username or the username spelled backwards.
    - Must contain the following four types of characters:
    - At least one uppercase letter
    - At least one lowercase letter
    - At least one number
    - At least one special character:!@$%^-_=+[{}]:,./?
  --components_install_mode.[N].component_user_password
    optional    string    body    Password of the default user of the component. The password is used for machine-machine connection of the ClickHouse component.
    - Must contain 8 to 32 characters.
    - Cannot be the username or the username spelled backwards.
    - Must contain the following four types of characters:
    - At least one uppercase letter
    - At least one lowercase letter
    - At least one number
    - At least one special character:!@$%^-_=+[{}]:,./?
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS AddComponent/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS AddComponent/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "components_install_mode": [
      {
        "component": "Kafka",
        "component_default_password": "string",
        "component_user_password": "string",
        "node_groups": [
          {
            "assigned_roles": [
              {}
            ],
            "name": "node_group_1"
          }
        ]
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS AddComponent/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Operation result of the mapping update request. Value **succeeded** indicates that the operation is successful, and value **failed** indicates that the operation fails.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "succeeded"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
