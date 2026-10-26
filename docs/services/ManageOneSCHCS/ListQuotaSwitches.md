# ListQuotaSwitches

查询支持的网络服务配额指标。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://access{endpoint}/rest/vdc/v3.0/quotas/switches"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|210次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/quotas/switches`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --cloud_infra_id
    optional    string    query    资源池标识，长度在1-255位。
  --cloud_infra_type
    optional    string    query    资源池类型，长度在1-255位。如FUSION_CLOUD，NFVI等。
  --region_id
    optional    string    query    地域ID，长度在1-255位。
  --service_id
    optional    string    query    服务标识，长度在1-255位。如vpc。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListQuotaSwitches --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListQuotaSwitches --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "cloud_infra_id": "value",
    "cloud_infra_type": "value",
    "region_id": "value",
    "service_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListQuotaSwitches --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "services": [
    {
      "cloud_infra_id": "FUSION_CLOUD_c-env-1",
      "cloud_infra_type": "FUSION_CLOUD",
      "quotas": [
        "vpc",
        "subnet",
        "securityGroup",
        "securityGroupRule",
        "publicIp",
        "vpn",
        "firewall",
        "loadbalancer",
        "listener",
        "vpcPeer",
        "physicalConnect",
        "shared_bandwidth",
        "endpoint",
        "endpoint_service"
      ],
      "region_id": "c-env-1",
      "service_id": "vpc"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
