# ListNetworks

This API is used to obtain information about created network resources in the system. This API is used when you need to query the network resource list recorded in the system when monitoring network status, planning resources, locating network faults, or auditing. Before using this API, ensure that you have the required permission and the network resources exist in the system. After the query, the API returns the network resource list, including the resource ID, type, status, and creation time. If you do not have the required permission, the network resources do not exist in the system, or the query parameter is incorrect, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/networks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --continue
    optional    string    query    **Definition**: Offset parameter of the pagination query. The value is obtained from the **metadata.continue** field in the response to the last pagination query. An empty value indicates no offset.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --labelSelector
    optional    string    query    **Definition**: Tag filter.
    **Constraints**: N/A.
    **Range**: N/A.
    **Default Value**: N/A.
  --limit
    optional    integer    query    **Definition**: Number of resources returned in a single pagination query
    **Constraints**: N/A
    **Range**: 0 to 500
    **Default Value**: **500**
```

## Examples

```bash
hcloud ModelArts ListNetworks --cli-profile=profileName --project_id=value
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
    - **NetworkList**: networks
  metadata.continue
    string    **Definition**: Next query position in pagination query.
    **Range**: N/A
  metadata.remainingItemCount
    integer    **Definition**: Number of remaining resources.
    **Range**: N/A
  items.[N].apiVersion
    string    **Definition**: API version of the resource.
    **Range**:
    - **v1**: The current resource version is v1.
  items.[N].kind
    string    **Definition**: Resource type.
    **Range**:
    - **Network**
  items.[N].metadata.name
    string    **Definition**: Network resource ID.
    **Range**: N/A
  items.[N].metadata.creationTimestamp
    string    **Definition**: Network creation time. For example, **2025-11-01T03:49:41Z**.
    **Range**: N/A
  items.[N].metadata.deletionTimestamp
    string    **Definition**: Network deletion time. Example: **2025-12-01T03:49:41Z**.
    **Range**: N/A
  items.[N].metadata.labels.os.modelarts/name
    string    **Definition**: Displayed name of a resource pool.
    **Range*: The value can contain 4 to 32 characters. It must start with a lowercase letter and cannot end with a hyphen (-). Digits and hyphens (-) are allowed.
  items.[N].metadata.labels.os.modelarts/workspace.id
    string    **Definition**: Workspace ID. [For details about how to obtain the ID, see [Querying the Workspace List](ListWorkspace.xml).] (tag:hc)
    **Range**: N/A
  items.[N].metadata.annotations.os.modelarts/description
    string    **Definition**: Network description.
    **Range**: The value cannot contain these characters: !<>=&"'.
  items.[N].spec.cidr
    string    **Definition**: CIDR value of a network.
    **Range**
    - **172.16.0.0/12** to **172.16.0.0/24**
    - **192.168.0.0/16** to **192.168.0.0/24**
  items.[N].spec.connection.peerConnectionList.[N].peerVpcId
    string    **Definition**: VPC ID of the peer end.
    **Range**: N/A
  items.[N].spec.connection.peerConnectionList.[N].peerSubnetId
    string    **Definition**: Subnet ID of the peer end.
    **Range**: N/A
  items.[N].spec.connection.peerConnectionList.[N].defaultGateWay
    boolean    **Definition**: Whether to create a default route. The default value is **false**.
    **Range**: N/A
  items.[N].status.phase
    string    **Definition**: Current status of a network resource.
    **Range**:
    - **Creating**: The network is being created.
    - **Active**: The network is functional.
    - **Abnormal**: The network is abnormal.
  items.[N].status.connectionStatus.peerConnectionStatus.[N].peerVpcId
    string    **Definition**: VPC ID of the peer end.
    **Range**: N/A
  items.[N].status.connectionStatus.peerConnectionStatus.[N].peerSubnetId
    string    **Definition**: Subnet ID of the peer end.
    **Range**: N/A
  items.[N].status.connectionStatus.peerConnectionStatus.[N].defaultGateWay
    boolean    **Definition**: Specifies whether to create a default route.
    **Range**: **false** (default value, indicating that no default route is created)
  items.[N].status.connectionStatus.peerConnectionStatus.[N].phase
    string    **Definition**: Connection status of the network.
    **Range**:
    - **Connecting**: The network is being connected.
    - **Active**: The network is connected properly.
    - **Abnormal**: The network connection is abnormal.
  items.[N].status.connectionStatus.sfsTurboStatus.[N].name
    string    **Definition**: Name of the SFS Turbo instance.
    **Range**: N/A
  items.[N].status.connectionStatus.sfsTurboStatus.[N].sfsId
    string    **Definition**: ID of the SFS Turbo instance.
    **Range**: N/A
  items.[N].status.connectionStatus.sfsTurboStatus.[N].connectionType
    string    **Definition**: association mode.
    **Range**:
    - **VpcPort**: passthrough through attached NICs
    - **Peering**: connection through VPC peering
  items.[N].status.connectionStatus.sfsTurboStatus.[N].ipAddr
    string    **Definition**: Access address of SFS Turbo.
    **Range**: N/A
  items.[N].status.connectionStatus.sfsTurboStatus.[N].status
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
  "items": [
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
        "connectionStatus": {},
        "phase": "Active"
      }
    }
  ],
  "kind": "NetworkList",
  "metadata": {}
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
