# UpdateDeployNode

批量更新节点信息。

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|10 tps|
|TP50请求时延|1000 ms|
|TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/cmdb/v2/deploy-nodes`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --[N].id
    required    string    body    节点ID
  --[N].bmcIp
    optional    string    body    物理服务器类型部署节点的bmcIp
  --[N].floatIpAddresses.[N].cloudServiceIndex
    optional    string    body    云服务索引
  --[N].floatIpAddresses.[N].fixedIp
    optional    string    body    固定IP
  --[N].floatIpAddresses.[N].floatIp
    optional    string    body    浮动IP
  --[N].fullUpdateFloatIps
    optional    boolean    body    是否全量更新浮动IP地址列表
  --[N].fullUpdateIps
    optional    boolean    body    是否全量更新IP地址列表
  --[N].ipAddresses.[N].gateway
    optional    string    body    网关
  --[N].ipAddresses.[N].ip
    optional    string    body    IP
  --[N].ipAddresses.[N].netMask
    optional    string    body    掩码
  --[N].ipAddresses.[N].netPlane
    optional    string    body    网络平面
  --[N].isLocal
    optional    boolean    body    是否本地
  --[N].mgmtIp
    optional    string    body    部署节点管理IP
  --[N].name
    optional    string    body    节点名称
  --[N].serverSn
    optional    string    body    部署节点的serverSn
  --[N].vmId
    optional    string    body    节点vmId
  --[N].vmNativeId
    optional    string    body    部署节点的vmNativeId
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS UpdateDeployNode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS UpdateDeployNode --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bmcIp": "value",
    "floatIpAddresses": [
      {
        "cloudServiceIndex": "value",
        "fixedIp": "value",
        "floatIp": "value"
      }
    ],
    "fullUpdateFloatIps": true,
    "fullUpdateIps": true,
    "id": "value",
    "ipAddresses": [
      {
        "gateway": "value",
        "ip": "value",
        "netMask": "value",
        "netPlane": "value"
      }
    ],
    "isLocal": true,
    "mgmtIp": "value",
    "name": "value",
    "serverSn": "value",
    "vmId": "value",
    "vmNativeId": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS UpdateDeployNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
