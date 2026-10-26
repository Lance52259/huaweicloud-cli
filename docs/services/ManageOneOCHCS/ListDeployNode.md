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

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ListDeployNode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListDeployNode --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ListDeployNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
