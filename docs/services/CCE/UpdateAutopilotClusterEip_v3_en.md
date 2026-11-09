# UpdateAutopilotClusterEip

This API is used to bind or unbind the public API server address of the cluster by cluster ID.
> The URL for cluster management is in the format of **https://Endpoint/uri**, where **uri** specifies the resource path for API access.

- Service: CCE (CCE)
- API Version: v3
- Request: `PUT /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/mastereip`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --spec.action
    optional    string    body    Binding or unbinding. Mandatory.
    - Binding: The value is fixed at {"action":"bind"}.
    - Unbinding: The value is fixed at {"action":"unbind"}.
  --spec.bandwidth
    optional    string    body    Bandwidth (This field has expired and is not recommended.)
  --spec.elasticIp
    optional    string    body    ENI IP (This field has expired and is not recommended.)
  --spec.spec.id
    optional    string    body    ENI ID. Mandatory.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE UpdateAutopilotClusterEip/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE UpdateAutopilotClusterEip/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "spec": {
      "action": "bind",
      "bandwidth": "string",
      "elasticIp": "string",
      "spec": {
        "id": "string"
      }
    }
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
hcloud CCE UpdateAutopilotClusterEip/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metadata.uid
    string    **Definition** 
    Unique ID 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.name
    string    **Definition** 
    Resource name 
    **Constraints**
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.labels.{*}
    string    **Definition** 
    Resource labels in key-value pairs. This is a reserved field. Inputting values will not work. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.annotations.{*}
    string    **Definition** 
    Resource annotations in the format of key-value pairs 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.updateTimestamp
    string    **Definition** 
    Update time 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.creationTimestamp
    string    **Definition** 
    Creation time 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.action
    string    A binding operation
  spec.spec.id
    string    ENI ID
  spec.spec.eip.bandwidth.size
    integer    **Definition** 
    Bandwidth size 
    **Constraints** 
    N/A 
    **Range** 
    N/A
    **Default Value** 
    N/A
  spec.spec.eip.bandwidth.sharetype
    string    **Definition**
    Bandwidth type 
    **Constraints** 
    N/A 
    **Range** 
    - PER: dedicated bandwidth. A dedicated bandwidth can only be used by one EIP. Each EIP can only be bound to one cloud resource, such as an ECS, a NAT gateway, or a load balancer. 
    - WHOLE: shared bandwidth. A shared bandwidth can be used by multiple pay-per-use EIPs. 
    
    **Default Value** 
    N/A
  spec.spec.IsDynamic
    boolean    Dynamic provisioning or not
  spec.elasticIp
    string    EIP
  status.privateEndpoint
    string    **Definition** 
    Private IP address for accessing a cluster (VIP in the case of an HA cluster) 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  status.publicEndpoint
    string    **Definition** 
    Public IP address for accessing a cluster 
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
  "metadata": {},
  "spec": {
    "action": "bind",
    "elasticIp": "8.8.8.8",
    "spec": {
      "IsDynamic": false,
      "eip": {
        "bandwidth": {
          "sharetype": "PER",
          "size": 5
        }
      },
      "id": "a757a69e-f920-455a-b1ba-d7a22db0fd50"
    }
  },
  "status": {
    "privateEndpoint": "https://192.168.3.238:5443",
    "publicEndpoint": "https://8.8.8.8:5443"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
