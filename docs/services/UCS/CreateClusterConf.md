# CreateClusterConf

获取集群安装时所需的配置信息，当前仅本地集群使用

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/clusters/{{clusterid}}/clusterconf`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clusterid
    required    string    path    集群id
  --ACCESS_EXTERNAL_LOAD_BALANCE
    optional    boolean    body    是否启用外部负载均衡器
  --CILIUM_IPV4POOL_CIDR
    optional    string    body    Cilium网络组件的IPv4地址池CIDR
  --DNS_SERVER_IP
    optional    string    body    DNS服务器IP地址
  --IAM_DOMAIN_ID
    optional    string    body    IAM域ID
  --MASTER-1
    optional    string    body    控制节点1IP地址
  --MASTER-2
    optional    string    body    控制节点2IP地址
  --MASTER-3
    optional    string    body    控制节点3IP地址
  --NETWORK_CIDR
    optional    string    body    容器网络的CIDR范围
  --NTP_SERVER_IP
    optional    string    body    NTP服务器IP地址
  --USERNAME
    optional    string    body    用户名
```

## 请求示例

1. 执行 `hcloud UCS CreateClusterConf --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS CreateClusterConf --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  {*}
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
