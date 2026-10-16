# ShowSubJobHistoryAgentListV3

查看子作业的Agent列表。
|SLA项|定义|
|-----|-----|
|请求成功率| ≥99.9%|
|可用性|Tier 1|
|数据一致性|最终一致，不一致时长<1min|
|吞吐量|60次/分钟|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/moautoops/v3/job-histories/{{jobHistoryId}}/agents`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --jobHistoryId
    required    string    path    历史作业Id。数字，最大长度19位。
  --limit
    optional    integer    query    单页数据量，最大1000，默认值为10。
  --offset
    optional    integer    query    偏移量，默认为0。
  --sortBy
    optional    string    query    排序字段，默认按照name排序。可取值为(name为设备名称):
    *  name
    *  ip
  --sortOrder
    optional    string    query    排序顺序，默认为降序。可取值为：
    * desc（降序）
    * asc （升序）
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowSubJobHistoryAgentListV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowSubJobHistoryAgentListV3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "jobHistoryId": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sortBy": "value",
    "sortOrder": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ShowSubJobHistoryAgentListV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agents": [
    {
      "agentId": "c8b07c71-0b9c-320a-9a2e-8d56631a17b6",
      "deviceName": "ManageOne-SMP01",
      "endTime": 1704197643200,
      "message": "",
      "startTime": 1704197643000,
      "status": "completed",
      "success": true
    },
    {
      "agentId": "c8b07c71-0b9c-320a-9a2e-8d56631a17b6",
      "deviceName": "ManageOne-SMP01",
      "endTime": 1704197643200,
      "message": "",
      "startTime": 1704197643000,
      "status": "completed",
      "success": true
    }
  ],
  "id": "1F661798DB8934DD98EFBDBD63000B25"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
