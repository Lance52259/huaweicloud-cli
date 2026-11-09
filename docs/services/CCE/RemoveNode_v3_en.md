# RemoveNode

This API is used to remove a node from a specified cluster.
>The URL for cluster management is in the format of https://Endpoint/uri. In the URL, **uri** indicates the resource path, that is, the path for API access.

- Service: CCE (CCE)
- API Version: v3
- Request: `PUT /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodes/operation/remove`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --removeNodeSystemSecurityGroup
    optional    boolean    query    **Definition** 
    Whether to unbind the default security group from a node when the node is removed 
    **Constraints** 
    N/A 
    **Range** 
    - **false**: The default security group is retained for the node when the node is removed. 
    - **true**: The default security group is unbound from the node when the node is removed. 
    
    **Default Value** 
    false
  --spec.nodes.[N].uid
    required    string    body    **Definition** 
    Node ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --apiVersion
    optional    string    body    **Definition** 
    API version 
    **Constraints** 
    The value is fixed and cannot be changed.
    **Range** 
    N/A
    **Default Value** 
    v3
  --kind
    optional    string    body    **Definition**
    API type
    **Constraints**
    The value is fixed and cannot be changed. 
    **Range** 
    N/A
    **Default Value** 
    RemoveNodesTask
  --spec.login.removeSSHKey
    optional    boolean    body    **Definition** 
    Whether to remove the key pair login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no SSH key can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  --spec.login.removeUserPassword
    optional    boolean    body    **Definition** 
    Whether to remove the password login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no user password can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  --spec.login.sshKey
    optional    string    body    **Details**:
    Name of the key pair used for login
    **Constraints**:
    None
    **Options**:
    N/A
    **Default value**:
    N/A
  --spec.login.userPassword.password
    optional    string    body    If a username and a password are used to create a node, this field is shielded in the response body.
    A password must meet the following complexity requirements:
    - Contains 8 to 26 characters.
    - Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?~#*)
    - Cannot contain the username or the username spelled backwards.
    The **password** field must be salted during node creation. For details, see [Adding a Salt in the password Field When Creating a Node](add-salt.xml).
  --spec.login.userPassword.username
    optional    string    body    Login account. Defaults to **root**.
  --status.jobID
    optional    string    body    **Definition** 
    Job ID, which is used by the caller to query the job progress. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints** 
    N/A
    **Range** 
    N/A 
    **Default Value** 
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE RemoveNode/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE RemoveNode/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "spec": {
      "login": {
        "removeSSHKey": true,
        "removeUserPassword": true,
        "sshKey": "string",
        "userPassword": {
          "password": "string",
          "username": "string"
        }
      },
      "nodes": [
        {
          "uid": "string"
        }
      ]
    },
    "status": {
      "jobID": "string"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "removeNodeSystemSecurityGroup": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE RemoveNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition** 
    API version 
    **Constraints** 
    The value is fixed and cannot be changed.
    **Range** 
    N/A
    **Default Value** 
    v3
  kind
    string    **Definition**
    API type
    **Constraints**
    The value is fixed and cannot be changed. 
    **Range** 
    N/A
    **Default Value** 
    RemoveNodesTask
  spec.login.sshKey
    string    **Details**:
    Name of the key pair used for login
    **Constraints**:
    None
    **Options**:
    N/A
    **Default value**:
    N/A
  spec.login.userPassword.username
    string    Login account. Defaults to **root**.
  spec.login.userPassword.password
    string    If a username and a password are used to create a node, this field is shielded in the response body.
    A password must meet the following complexity requirements:
    - Contains 8 to 26 characters.
    - Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?~#*)
    - Cannot contain the username or the username spelled backwards.
    The **password** field must be salted during node creation. For details, see [Adding a Salt in the password Field When Creating a Node](add-salt.xml).
  spec.login.removeUserPassword
    boolean    **Definition** 
    Whether to remove the password login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no user password can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  spec.login.removeSSHKey
    boolean    **Definition** 
    Whether to remove the key pair login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no SSH key can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  spec.nodes.[N].uid
    string    **Definition** 
    Node ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  status.jobID
    string    **Definition** 
    Job ID, which is used by the caller to query the job progress. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints** 
    N/A
    **Range** 
    N/A 
    **Default Value** 
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v3",
  "kind": "RemoveNodesTask",
  "spec": {
    "login": {
      "sshKey": "KeyPair-001"
    },
    "nodes": [
      {
        "uid": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
      },
      {
        "uid": "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy"
      }
    ]
  },
  "status": {
    "jobID": "2ec9b78d-9368-46f3-8f29-d1a95622a568"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
