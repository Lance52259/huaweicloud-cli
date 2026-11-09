# DeleteNetwork

This API is used to remove specified network resources. This API is used when you need to delete a specified network resource when the network resource is no longer required, the configuration is incorrect, or resources need to be cleared. Before using this API, ensure that the network resource exists and you have the administrator permissions. After the deletion, the specified network resource is permanently removed, and related configurations and associations are cleared. If the specified network resource does not exist, you do not have the operation permission, or the resource is depended on by other resources, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/networks/{{network_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --network_name
    required    string    path    **Definition**: Network resource name.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts DeleteNetwork --cli-profile=profileName --project_id=value --network_name=value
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
    "deletionTimestamp": "2022-09-16T10:06:27Z",
    "labels": {
      "os.modelarts/name": "network-7a03",
      "os.modelarts/workspace.id": "0"
    },
    "name": "network-7a03-86c13962597848eeb29c5861153a391f"
  },
  "spec": {
    "cidr": "192.168.128.0/17",
    "connection": {
      "peerConnectionList": [
        {
          "defaultGateWay": false,
          "peerSubnetId": "42aeebc3-f7c7-45aa-b884-e6e9ac2f841d",
          "peerVpcId": "03e4f4d7-fc62-409b-9c52-df885525e30b"
        }
      ]
    }
  },
  "status": {
    "connectionStatus": {
      "peerConnectionStatus": [
        {
          "defaultGateWay": false,
          "peerSubnetId": "42aeebc3-f7c7-45aa-b884-e6e9ac2f841d",
          "peerVpcId": "03e4f4d7-fc62-409b-9c52-df885525e30b",
          "phase": "Active"
        }
      ]
    },
    "phase": "Active"
  }
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ModelArts.50025001",
  "error_msg": "Network not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
