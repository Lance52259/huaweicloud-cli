# UpdateSubscriptionInfo

修改订阅任务的信息

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/subscriptions/{{job_id}}/info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DRS UpdateSubscriptionInfo/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS UpdateSubscriptionInfo/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "consume_time": 0,
    "description": "string",
    "name": "string"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS UpdateSubscriptionInfo/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
