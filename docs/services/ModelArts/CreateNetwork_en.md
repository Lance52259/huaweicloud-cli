# CreateNetwork

This API is used to create network resources in a system. This API is used when you need to create network resources, such as virtual networks, subnets, or routes, when you need to expand services, plan resources, or adjust the network architecture. Before using this API, ensure that you have the administrator permission and the system has sufficient resources to create network resources. After the creation, the network resources will be added to the system for future service configurations. If you do not have the required permission, the resources are insufficient, or the input parameter is incorrect, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/networks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --apiVersion
    required    string    body    **Definition**: API version.
    **Constraints**: N/A
    **Range**:
    - **v1**
    **Default Value**: N/A
  --kind
    required    string    body    **Definition**: Resource type.
    **Constraints**: N/A
    **Range**:
    - **Network**
    **Default Value**: N/A
  --metadata.labels.os.modelarts/name
    required    string    body    **Definition**: Displayed name of a resource pool.
    **Range*: The value can contain 4 to 32 characters. It must start with a lowercase letter and cannot end with a hyphen (-). Digits and hyphens (-) are allowed.
  --spec.cidr
    required    string    body    **Definition**: CIDR value of a network.
    **Range**
    - **172.16.0.0/12** to **172.16.0.0/24**
    - **192.168.0.0/16** to **192.168.0.0/24**
  --metadata.labels.os.modelarts/workspace.id
    optional    string    body    **Definition**: Workspace ID. [For details about how to obtain the ID, see [Querying the Workspace List](ListWorkspace.xml).] (tag:hc)
    **Range**: N/A
  --spec.connection.peerConnectionList.[N].defaultGateWay
    optional    boolean    body    **Definition**: Whether to create a default route. The default value is **false**.
    **Range**: N/A
  --spec.connection.peerConnectionList.[N].peerSubnetId
    optional    string    body    **Definition**: Subnet ID of the peer end.
    **Range**: N/A
  --spec.connection.peerConnectionList.[N].peerVpcId
    optional    string    body    **Definition**: VPC ID of the peer end.
    **Range**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateNetwork --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "v1",
    "kind": "Network",
    "metadata": {
      "labels": {
        "os": {
          "modelarts/name": "",
          "modelarts/workspace": {
            "id": "string"
          }
        }
      }
    },
    "spec": {
      "cidr": "192.168.20.0/24",
      "connection": {
        "peerConnectionList": [
          {
            "defaultGateWay": true,
            "peerSubnetId": "string",
            "peerVpcId": "string"
          }
        ]
      }
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**: API version of the resource.
    **Range**:
    - **v1**: The current resource version is v1.
  kind
    string    **Definition**: Resource type.
    **Range**:
    - **Network**
  metadata.name
    string    **Definition**: Network resource ID.
    **Range**: N/A
  metadata.creationTimestamp
    string    **Definition**: Network creation time. For example, **2025-11-01T03:49:41Z**.
    **Range**: N/A
  metadata.deletionTimestamp
    string    **Definition**: Network deletion time. Example: **2025-12-01T03:49:41Z**.
    **Range**: N/A
  metadata.labels.os.modelarts/name
    string    **Definition**: Displayed name of a resource pool.
    **Range*: The value can contain 4 to 32 characters. It must start with a lowercase letter and cannot end with a hyphen (-). Digits and hyphens (-) are allowed.
  metadata.labels.os.modelarts/workspace.id
    string    **Definition**: Workspace ID. [For details about how to obtain the ID, see [Querying the Workspace List](ListWorkspace.xml).] (tag:hc)
    **Range**: N/A
  metadata.annotations.os.modelarts/description
    string    **Definition**: Network description.
    **Range**: The value cannot contain these characters: !<>=&"'.
  spec.cidr
    string    **Definition**: CIDR value of a network.
    **Range**
    - **172.16.0.0/12** to **172.16.0.0/24**
    - **192.168.0.0/16** to **192.168.0.0/24**
  spec.connection.peerConnectionList.[N].peerVpcId
    string    **Definition**: VPC ID of the peer end.
    **Range**: N/A
  spec.connection.peerConnectionList.[N].peerSubnetId
    string    **Definition**: Subnet ID of the peer end.
    **Range**: N/A
  spec.connection.peerConnectionList.[N].defaultGateWay
    boolean    **Definition**: Whether to create a default route. The default value is **false**.
    **Range**: N/A
  status.phase
    string    **Definition**: Current status of a network resource.
    **Range**:
    - **Creating**: The network is being created.
    - **Active**: The network is functional.
    - **Abnormal**: The network is abnormal.
  status.connectionStatus.peerConnectionStatus.[N].peerVpcId
    string    **Definition**: VPC ID of the peer end.
    **Range**: N/A
  status.connectionStatus.peerConnectionStatus.[N].peerSubnetId
    string    **Definition**: Subnet ID of the peer end.
    **Range**: N/A
  status.connectionStatus.peerConnectionStatus.[N].defaultGateWay
    boolean    **Definition**: Specifies whether to create a default route.
    **Range**: **false** (default value, indicating that no default route is created)
  status.connectionStatus.peerConnectionStatus.[N].phase
    string    **Definition**: Connection status of the network.
    **Range**:
    - **Connecting**: The network is being connected.
    - **Active**: The network is connected properly.
    - **Abnormal**: The network connection is abnormal.
  status.connectionStatus.sfsTurboStatus.[N].name
    string    **Definition**: Name of the SFS Turbo instance.
    **Range**: N/A
  status.connectionStatus.sfsTurboStatus.[N].sfsId
    string    **Definition**: ID of the SFS Turbo instance.
    **Range**: N/A
  status.connectionStatus.sfsTurboStatus.[N].connectionType
    string    **Definition**: association mode.
    **Range**:
    - **VpcPort**: passthrough through attached NICs
    - **Peering**: connection through VPC peering
  status.connectionStatus.sfsTurboStatus.[N].ipAddr
    string    **Definition**: Access address of SFS Turbo.
    **Range**: N/A
  status.connectionStatus.sfsTurboStatus.[N].status
    string    **Definition**: Connection status of SFS Turbo.
    **Range**:
    - **Active**: The SFS connection is normal.
    - **Abnormal**: The SFS connection is abnormal.
    - **Creating**: The SFS connection is being set up.
    - **Deleting**: The SFS connection is being deleted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v1",
  "kind": "Network",
  "metadata": {
    "annotations": {},
    "creationTimestamp": "2022-09-16T09:44:59Z",
    "labels": {
      "os.modelarts/name": "network-7a03",
      "os.modelarts/workspace.id": "0"
    },
    "name": "network-7a03-86c13962597848eeb29c5861153a391f"
  },
  "spec": {
    "cidr": "192.168.128.0/17",
    "connection": {}
  },
  "status": {
    "phase": ""
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
