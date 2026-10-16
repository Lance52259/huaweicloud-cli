# CreateClusterConf

This API is used to obtain the configuration required for cluster installation (currently, only for on-premises clusters).

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/clusters/{{clusterid}}/clusterconf`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clusterid
    required    string    path    Cluster ID
  --ACCESS_EXTERNAL_LOAD_BALANCE
    optional    boolean    body    Whether to enable an external load balancer
  --CILIUM_IPV4POOL_CIDR
    optional    string    body    CIDR block of the IPv4 address pool of the Cilium network component
  --DNS_SERVER_IP
    optional    string    body    IP address of a DNS server
  --IAM_DOMAIN_ID
    optional    string    body    IAM domain ID
  --MASTER-1
    optional    string    body    IP address of master node 1
  --MASTER-2
    optional    string    body    IP address of master node 2
  --MASTER-3
    optional    string    body    IP address of master node 3
  --NETWORK_CIDR
    optional    string    body    Container network CIDR block
  --NTP_SERVER_IP
    optional    string    body    IP address of a NTP server
  --USERNAME
    optional    string    body    Username
```

## Examples

1. Run `hcloud UCS CreateClusterConf --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS CreateClusterConf --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ACCESS_EXTERNAL_LOAD_BALANCE": true,
    "CILIUM_IPV4POOL_CIDR": "value",
    "DNS_SERVER_IP": "value",
    "IAM_DOMAIN_ID": "value",
    "MASTER-1": "value",
    "MASTER-2": "value",
    "MASTER-3": "value",
    "NETWORK_CIDR": "value",
    "NTP_SERVER_IP": "value",
    "USERNAME": "value"
  },
  "path": {
    "clusterid": "value"
  }
}
```

```bash
hcloud UCS CreateClusterConf --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  {*}
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ACCESS_EXTERNAL_LOAD_BALANCE": false,
  "CILIUM_IPV4POOL_CIDR": "10.16.0.0/16",
  "DNS_SERVER_IP": "3.1.1.1",
  "IAM_DOMAIN_ID": "a934cc67ec7e4910b04098cc5689505b",
  "IAM_ENDPOINT": "https://iam.cn-north-5.ulanqab.huawei.com",
  "IMAGES_PACKAGE_PATH": "https://ucs-onprem.obs.cn-north-5.ulanqab.huawei.com/packages/ucs-onpremise/25.3.0/ucs-onpremise_images_25.3.0.2_amd64.tar.gz",
  "INSTALL_NTP": false,
  "MASTER-1": "1.1.1.1",
  "MASTER-2": "2.1.1.1",
  "MASTER-3": "3.1.1.1",
  "NETWORK_CIDR": "10.16.0.0/16",
  "NETWORK_PROVIDER": "cilium",
  "NTP_SERVER_IP": "null",
  "PACKAGE_PATH": "https://ucs-onprem.obs.cn-north-5.ulanqab.huawei.com/packages/ucs-onpremise/25.3.0/ucs-onpremise_25.3.0.2_amd64.tar.gz",
  "PROXY_MODE": "ebpf",
  "TAINT_MANAGE": "yes",
  "TIMEZONE": "Asia/Shanghai",
  "USERNAME": "root",
  "VIRTUAL_IP": "4.1.1.1"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
