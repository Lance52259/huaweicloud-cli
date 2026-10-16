# ShowKubernetesEndpointInfo

This API is used to query Kubernetes endpoint details.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/kubernetes/endpoint/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    query    Endpoint ID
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
hcloud HSS ShowKubernetesEndpointInfo --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    id
  name
    string    Endpoint name
  service_name
    string    Service name
  namespace
    string    Namespaces
  creation_timestamp
    integer    Creation timestamp.
  cluster_name
    string    Cluster Name
  labels
    string    Label
  association_service
    boolean    Whether a service is associated
  endpoint_pod_list.[N].id
    string    ID
  endpoint_pod_list.[N].endpoint_id
    string    Associated endpoint ID.
  endpoint_pod_list.[N].pod_ip
    string    pod IP
  endpoint_pod_list.[N].pod_name
    string    Pod name
  endpoint_pod_list.[N].available
    boolean    Available
  endpoint_port_list.[N].id
    string    ID
  endpoint_port_list.[N].endpoint_id
    string    Associated endpoint ID.
  endpoint_port_list.[N].name
    string    Port name.
  endpoint_port_list.[N].protocol
    string    Service agreement
  endpoint_port_list.[N].port
    integer    Port number
  endpoint_port_list.[N].app_protocol
    string    Application protocol
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "association_service": true,
  "cluster_name": "glz-2480",
  "creation_timestamp": 1720686822000,
  "endpoint_pod_list": [],
  "endpoint_port_list": [
    {
      "endpoint_id": "03eeade9-xxxx-xxxx-xxxx-fdf896b4aeb8",
      "name": "https",
      "port": 10451,
      "protocol": "TCP"
    }
  ],
  "id": "03eeade9-xxxx-xxxx-xxxx-fdf896b4aeb8",
  "labels": "{\"app\":\"proxy-exporter\",\"proxy-exporter\":\"metrics\",\"version\":\"v1\"}",
  "name": "proxy-exporter",
  "namespace": "kube-system",
  "service_name": "proxy-exporter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
