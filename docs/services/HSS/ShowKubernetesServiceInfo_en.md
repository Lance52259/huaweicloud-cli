# ShowKubernetesServiceInfo

This API is used to query Kubernetes service details.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/kubernetes/service/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    query    Service ID.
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

```bash
hcloud HSS ShowKubernetesServiceInfo --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Service ID
  name
    string    Service name
  endpoint_name
    string    Endpoint name
  namespace
    string    Namespaces
  creation_timestamp
    integer    Creation timestamp.
  cluster_name
    string    Cluster name
  labels
    string    Label
  type
    string    **Definition**
    Service type (access mode)
    **Constraints**
    N/A
    **Range**
    - **ClusterIP**: accessible only to internal personnel
    - **NodePort**: exposed externally using NodePort
    - **LoadBalancer**: exposed externally using LoadBalancer
    
    **Default Value**
    N/A
  cluster_ip
    string    Cluster IP address
  selector
    string    Selector
  session_affinity
    string    Session affinity
  service_port_list.[N].id
    string    ID
  service_port_list.[N].service_id
    string    Associated service ID
  service_port_list.[N].name
    string    Port name.
  service_port_list.[N].protocol
    string    Service agreement
  service_port_list.[N].port
    integer    Port number
  service_port_list.[N].target_port
    string    Backend container port
  service_port_list.[N].node_port
    integer    Node port
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_ip": "10.247.69.251",
  "cluster_name": "glz-2451",
  "creation_timestamp": 1720765128000,
  "endpoint_name": "prometheus-operator",
  "id": "048fa7bd-xxxx-xxxx-xxxx-a2bf44ae8d65",
  "labels": "{\"app\":\"prometheus-operator\",\"app.kubernetes.io/managed-by\":\"Helm\",\"release\":\"cceaddon-cie-collector\"}",
  "name": "prometheus-operator",
  "namespace": "monitoring",
  "selector": "{\"app\":\"prometheus-operator\"}",
  "service_port_list": [
    {
      "id": "8cf93aff-xxxx-xxxx-xxxx-4e906c84b68f",
      "name": "http",
      "node_port": 10722,
      "port": 8080,
      "protocol": "TCP",
      "service_id": "048fa7bd-xxxx-xxxx-xxxx-a2bf44ae8d65",
      "target_port": "http"
    },
    {
      "id": "b509362b-xxxxx-xxxx-xxxx-53fefc664c5e",
      "name": "ready",
      "node_port": 10723,
      "port": 8081,
      "protocol": "TCP",
      "service_id": "048fa7bd-xxxx-xxxx-xxxx-a2bf44ae8d65",
      "target_port": "8081"
    }
  ],
  "session_affinity": "None",
  "type": "ClusterIP"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
