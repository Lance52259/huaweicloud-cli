# CheckCloudServiceOperate

校验CMDB云服务树的完整性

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
- 请求方式：`GET /rest/cmdb/v3/cloud-services/{{indexName}}/action/check`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --indexName
    required    string    path    云服务索引
  --regionId
    required    string    query    区域标识，通过查询区域信息接口获取该参数值
```

## 请求示例

```bash
hcloud ManageOneOCHCS CheckCloudServiceOperate --cli-profile=profileName --indexName=value --regionId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errorMessage": {
    "abnormalTreeStructure": [
      {
        "detail": "No subtree found, parent tree is CCE-Static_sa-fb-1",
        "index": "CCE-Static_sa-fb-1",
        "type": "Component"
      }
    ],
    "agentStatusAbnormal": [
      {
        "detail": "The agent status is abnormal.",
        "index": "127.0.0.1",
        "type": "agent"
      }
    ],
    "illegalVersion": {
      "detail": "The cloudService's version number is --,It's illegal.",
      "index": "CCE",
      "type": "CloudService"
    },
    "nodeIllegalIp": [
      {
        "detail": "The IP address of node CCE-PaaS-CFE-Mgr01_sa-fb-1 is incorrect.",
        "index": "CCE-PaaS-CFE-Mgr01_sa-fb-1",
        "type": "Node"
      }
    ],
    "nodeNotAssociatedWithHost": [
      {
        "detail": "Node CCE-PaaS-CFE-Mgr01_sa-fb-1 is not associated with a host.",
        "index": "CCE-PaaS-CFE-Mgr01_sa-fb-1",
        "type": "Node"
      }
    ],
    "nodeNotDeployAgent": [
      {
        "detail": "No agent is installed on node CCE-PaaS-CFE-Mgr01_sa-fb-1",
        "index": "CCE-PaaS-CFE-Mgr01_sa-fb-1",
        "type": "Node"
      }
    ]
  },
  "result": false
}
```

## 常见错误码

该云服务暂无内置错误码数据。
