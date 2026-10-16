# ListKubernetesServiceDetails

This API is used to query the Kubernetes service list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/kubernetes/services`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_name
    optional    string    query    Cluster name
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
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --name
    optional    string    query    Service name
  --namespace
    optional    string    query    Namespaces
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
```

## Examples

1. Run `hcloud HSS ListKubernetesServiceDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListKubernetesServiceDetails --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "name": "value",
    "namespace": "value",
    "offset": 1
  }
}
```

```bash
hcloud HSS ListKubernetesServiceDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of services.
  last_update_time
    integer    Updated
  service_info_list.[N].id
    string    id
  service_info_list.[N].name
    string    Service name
  service_info_list.[N].endpoint_name
    string    Endpoint name
  service_info_list.[N].namespace
    string    Namespaces
  service_info_list.[N].creation_timestamp
    integer    Creation timestamp.
  service_info_list.[N].type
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
  service_info_list.[N].cluster_ip
    string    Cluster IP address
  service_info_list.[N].cluster_name
    string    Cluster name
  service_info_list.[N].cluster_type
    string    Cluster type. Its value can be:
    - **k8s**: native Kubernetes cluster
    - **cce**: CCE cluster
    - **ali**: Alibaba Cloud cluster
    - **tencent**: Tencent Cloud cluster
    - **azure**: Microsoft Azure Cloud cluster
    - **aws**: AWS Cloud cluster
    - **self_built_hw**: customer-built cluster on Huawei Cloud
    - **self_built_idc**: IDC on-premises cluster
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "last_update_time": 1744311874662,
  "service_info_list": [
    {
      "cluster_ip": "10.247.69.251",
      "cluster_name": "yescrypt",
      "cluster_type": "self_built_hw",
      "creation_timestamp": 1720765128000,
      "endpoint_name": "prometheus-operator",
      "id": "1aee3ca1-69f0-4390-a7e5-adcf90e4728f",
      "name": "proxy-exporter",
      "namespace": "monitoring",
      "type": "ClusterIP"
    }
  ],
  "total_num": 21
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
