# UpdateSubscriptionInfo

修改订阅任务的信息

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/subscriptions/{{job_id}}/info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --consume_time
    optional    integer    body    消费时间点，在修改完消费时间点后，拉取到的增量数据从修改后的消费时间点开始。
    约束：修改的时间点必须在订阅任务的时间范围内（从任务创建到当前时间之间），取值为时间戳，例如：1769393264000。
  --description
    optional    string    body    描述
  --name
    optional    string    body    任务名称
    约束：任务名称在4位到50位之间，不区分大小写，可以包含字母、数字、中划线或下划线，不能包括其他特殊字符。
    - 最小长度：4
    - 最大长度：50
```

## 请求示例

1. 执行 `hcloud DRS UpdateSubscriptionInfo/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS UpdateSubscriptionInfo/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "consume_time": 1,
    "description": "value",
    "name": "value"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS UpdateSubscriptionInfo/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    空响应体。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS. 10130018",
  "error_msg": "The subscription task cannot have a consumption time set if it is not started. "
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
