# ListDeployNode

条件查询节点信息列表。

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|10 tps|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/cmdb/v2/deploy-nodes`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --idList
    optional    string    query    部署节点ID，多个ID用逗号分隔
  --name
    optional    string    query    节点名称
  --pageNo
    optional    string    query    页码，如果pageSize不为空，则pageNo不能为空。
  --pageSize
    optional    string    query    页大小，最大值1000，如果pageNo不为空，则pageSize不能为空。
  --regionId
    optional    string    query    区域标识，通过查询区域信息接口获取该参数值
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListDeployNode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListDeployNode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "idList": "value",
    "name": "value",
    "pageNo": "value",
    "pageSize": "value",
    "regionId": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListDeployNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "floatIpAddressess": [
      {
        "cloudServiceIndex": "DMK",
        "fixedIp": "192.168.0.0",
        "floatIp": "192.168.0.0"
      }
    ],
    "id": "C726DF8E2E8446FDA17D6D3B7C495DFF",
    "ipAddressess": [
      {
        "floatIp": "192.168.0.0",
        "gateway": "192.168.0.0",
        "ip": "192.168.0.0",
        "netMask": "255.255.0.0",
        "netPlane": "DMZ"
      }
    ],
    "name": "ECS",
    "regionId": "011DCE6E38733FD39D4FA0758CD50D17"
  }
]
```

## 常见错误码

该云服务暂无内置错误码数据。
