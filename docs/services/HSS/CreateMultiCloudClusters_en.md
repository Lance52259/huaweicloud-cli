# CreateMultiCloudClusters

This API is used to create a multi-cloud cluster.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/container/kubernetes/multi-cloud/clusters`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --kube_config
    required    string    body    kubeconfig file
  --anp_proxy
    optional    string    body    ANP Proxy Address
  --certificate_expiration_date
    optional    integer    body    End time of the certificate validity period
  --container_name
    optional    string    body    Container Name
  --current_expiration_date
    optional    integer    body    End time of the current validity period
  --dns_config
    optional    string    body    User-defined DNS configuration. One or more IP addresses are separated by semicolons (;).
  --dns_policy
    optional    string    body    DNS Policy:
    - default: inherits the domain name resolution configuration of the cluster node.
    - clusterfirst: queries the CoreDNS service in a cluster.
    - clusterfirstwithhostnet: forcibly uses the ClusterFirst policy in hostNetwork mode.
    - none: ignores the DNS policy of the cluster and use the customized DNS configuration.
  --hostguard_proxy
    optional    string    body    Hostguard Proxy Address
  --image_arch
    optional    string    body    Image architecture type:
    - x86
    - arm
  --image_repo
    optional    string    body    Image repository address
  --image_repo_password
    optional    string    body    Password of an image repository
  --image_repo_type
    optional    string    body    **Definition**
    Image repository type.
    **Constraints**
    - **harbor: Harbor image repository
    - **quay**: Quay image repository
    - **jfrog**: JFrog image repository
    - **other**: other image repository
    
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --image_repo_username
    optional    string    body    Username of an image repository
  --name
    optional    string    body    Cluster Name
  --organization
    optional    string    body    Organization
  --provider
    optional    string    body    **Definition**
    cluster service provider.
    **Constraints**
      - **ali**: Alibaba
      - **tencent**: Tencent
      - **azure**: Microsoft
      - **aws**: AWS
      - **self_built_hw**: Huawei-built
      - **self_built_idc**: IDC on-premises
    
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --server
    optional    string    body    API server address of a cluster
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS CreateMultiCloudClusters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateMultiCloudClusters --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "anp_proxy": "10.10.10.10",
    "certificate_expiration_date": 1715356800000,
    "container_name": "pod",
    "current_expiration_date": 1715356800000,
    "dns_config": "10.10.10.10;20.20.20.20",
    "dns_policy": "default",
    "hostguard_proxy": "10.10.10.10",
    "image_arch": "x86",
    "image_repo": "harbor.com",
    "image_repo_password": 123456,
    "image_repo_type": "Other",
    "image_repo_username": "me",
    "kube_config": "apiVersion: v1\n clusters:\n - cluster:\n certificate-authority-data:\n server: https://0.0.0.0:6443\n name: kubernetes\n contexts:\n - context:\n cluster: kubernetes\n user: kubernetes-admin\n name: kubernetes-admin@kubernetes\n current-context: kubernetes-admin@kubernetes\n kind: Config",
    "name": "cluster1",
    "organization": "user",
    "provider": "tencent",
    "server": "https://0.0.0.0"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS CreateMultiCloudClusters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cluster_id
    string    Cluster ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_id": "6f2b5593-7855-4dbd-aebe-4f736708b8db"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
