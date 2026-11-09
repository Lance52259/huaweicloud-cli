# CreateClusterConf

This API is used to obtain the configuration required for cluster installation (currently, only for on-premises clusters).

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/clusters/{{clusterid}}/clusterconf`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS CreateClusterConf --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS CreateClusterConf --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ACCESS_EXTERNAL_LOAD_BALANCE": true,
    "CILIUM_IPV4POOL_CIDR": "string",
    "DNS_SERVER_IP": "string",
    "IAM_DOMAIN_ID": "string",
    "MASTER-1": "string",
    "MASTER-2": "string",
    "MASTER-3": "string",
    "NETWORK_CIDR": "string",
    "NTP_SERVER_IP": "string",
    "USERNAME": "string"
  },
  "path": {
    "clusterid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS CreateClusterConf --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
