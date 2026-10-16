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

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneOCHCS UpdateDeployNode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS UpdateDeployNode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneOCHCS UpdateDeployNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
