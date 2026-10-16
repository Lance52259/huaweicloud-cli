# ListInstanceSubscription

获取实例健康报告订阅列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/health-report/{{instance_id}}/get-instance-subscription-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
```

## 请求示例

```bash
hcloud DAS ListInstanceSubscription --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].subscribe_id
    string    订阅ID
  [N].instance_id
    string    实例ID
  [N].project_id
    string    租户在某一Region下的项目ID
  [N].protocol
    string    协议
  [N].endpoint
    string    地址
  [N].topic
    string    主题
  [N].topic_urn
    string    主题地址
  [N].obs_bucket_name
    string    桶名
  [N].level
    string    风险等级
  [N].locale
    string    语言
  [N].extra
    object    额外信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  "string"
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
