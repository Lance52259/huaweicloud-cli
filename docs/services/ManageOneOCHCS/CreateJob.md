# CreateJob

根据调用方发送的数据对指定的告警进行相应的操作。

|SLA项|定义|
|-----|-----|
|请求成功率| >=99%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量（tiny2）|5tps|
|吞吐量（small）|5tps|
|吞吐量（medium）|5tps|
|吞吐量（large）|5tps|
|TP50请求时延|300ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/fault/v1/operation-jobs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --[N].params.{*}
    required    string    body    操作类型和操作参数的映射。
```

## 请求示例

```bash
hcloud ManageOneOCHCS CreateJob --cli-profile=profileName --[N].params.{*}=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "resultCode": "4bd431c6-3bee-403f-9d5b-424fe6895a99"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
