# ShowSubJobHistoryAgentResultV3

查看历史作业下某个子历史作业的agent的执行结果。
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
- 请求方式：`GET /rest/moautoops/v3/job-histories/{{jobHistoryId}}/agents/{{agentId}}/result`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agentId
    required    string    path    设备agentId。
  --jobHistoryId
    required    string    path    历史作业Id。数字，最大长度19位。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowSubJobHistoryAgentResultV3 --cli-profile=profileName --agentId=value --jobHistoryId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agentId": "c8b07c71-0b9c-320a-9a2e-8d56631a17b6",
  "deviceName": "ManageOne-SMP01",
  "endTime": 1704197643200,
  "id": "1F661798DB8934DD98EFBDBD63000B25",
  "message": "completed",
  "outputFiles": [
    {
      "name": "crontab_file",
      "store_name": "2024-11-04-11-09-39.160990200-DESKTOP-JBHATG6-10.182.126.233-crontab"
    },
    {
      "name": "log_file",
      "store_name": "2024-11-04-11-09-39.166213200-DESKTOP-JBHATG6-10.182.126.233-messages"
    }
  ],
  "result": {
    "arguments": {
      "fileCount": "111",
      "hostname": "ManageOne-SMP01"
    },
    "code": 127,
    "stdout": "hello, autoops"
  },
  "startTime": 1704197643000,
  "status": "",
  "success": true
}
```

## 常见错误码

该云服务暂无内置错误码数据。
