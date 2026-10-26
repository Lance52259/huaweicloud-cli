# DeleteJob

根据job-id取消当前Job包含的未开始告警操作。

|SLA项|定义|
|-----|-----|
|请求成功率| >=99%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量（tiny2）|5tps|
|吞吐量（small）|5tps|
|吞吐量（medium）|5tps|
|吞吐量（large）|5tps|
|TP50请求时延|200ms|
|TP99.9请求时延|2000ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`DELETE /rest/fault/v1/operation-jobs/{{job-id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --job-id
    required    string    path    任务ID，告警操作任务提交时由告警服务分配并返回给任务提交者。
```

## 请求示例

```bash
hcloud ManageOneOCHCS DeleteJob --cli-profile=profileName --job-id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resultCode": "success"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
