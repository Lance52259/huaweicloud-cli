# OperationIdJobProgress

根据job-id查询告警操作进度（已完成的JOB，操作结果最长保存11分钟；非北向接口查询进度查询一次后即删除该JOB）。

|SLA项|定义|
|-----|-----|
|请求成功率| >=99%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量（tiny2）|5tps|
|吞吐量（small）|5tps|
|吞吐量（medium）|5tps|
|吞吐量（large）|5tps|
|TP50请求时延|100ms|
|TP99.9请求时延|2000ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/fault/v1/operation-jobs/{{job-id}}/progress`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job-id
    required    string    path    任务ID，告警操作任务提交时由告警服务分配并返回给任务提交者。
```

## 请求示例

```bash
hcloud ManageOneOCHCS OperationIdJobProgress --cli-profile=profileName --job-id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errMsg": null,
  "extMap": {
    "ignored": [
      "210061",
      "215016",
      "210055",
      "210053"
    ],
    "notExisted": [
      "159986"
    ],
    "successed": [
      "210001",
      "210002"
    ]
  },
  "failedNum": 1,
  "failureIdList": [
    1111
  ],
  "finishNum": 2,
  "totalNum": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
