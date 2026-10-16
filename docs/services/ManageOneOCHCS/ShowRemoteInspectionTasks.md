# ShowRemoteInspectionTasks

查询远程巡检任务

  |SLA项|定义|
  |-----|-----|
  |请求成功率| ≥99%|
  |可用性|Tier 1|
  |数据一致性|最终一致，不一致时长<1min|
  |吞吐量|500 次/分钟|
  |TP50请求时延|500 ms|
  |TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /oc/fusioncare/v1/tasks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --item_id
    required    string    query    巡检项ID，获取参考“系统维护”章节中“创建远程巡检任务”接口，从接口参数中items字段中获取
  --task_id
    required    string    query    任务ID，获取参考“系统维护”章节中“创建远程巡检任务”接口，从接口响应结果中的data字段获取
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowRemoteInspectionTasks --cli-profile=profileName --item_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resultList": [
    {
      "data": "{\"1103\":\"00000005\"}",
      "message": "inspect task is running, agent not report data. agent taskId is 1234",
      "resultCode": "00000005"
    },
    {
      "data": "{\"1104\":\"00000007\"}",
      "message": "the execute task is not exist. subtask is not exist",
      "resultCode": "00000007"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
