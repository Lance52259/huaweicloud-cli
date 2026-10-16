# AddEmailTemplate

新增邮件模板

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/batch-inspection/email-template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datastore_type
    required    string    body    数据库类型
  --group_id.[N]
    required    array<integer>    body    实例组ID列表
  --health_rank.[N]
    required    array<string>    body    健康等级列表
  --inspection_time
    required    string    body    诊断时间，12:00-12:00（默认）或00:00-00:00
  --send_time
    required    string    body    发送时间
  --template_name
    required    string    body    邮件模板名称
  --time_zone
    required    string    body    时区
  --email
    optional    string    body    邮箱地址
  --obs_bucket_name
    optional    string    body    OBS桶名
  --service_uri
    optional    string    body    服务地址
  --topic
    optional    string    body    主题名称
  --topic_urn
    optional    string    body    主题标识符
```

## 请求示例

1. 执行 `hcloud DAS AddEmailTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS AddEmailTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "datastore_type": "value",
    "email": "value",
    "group_id": [
      {}
    ],
    "health_rank": [
      {}
    ],
    "inspection_time": "value",
    "obs_bucket_name": "value",
    "send_time": "value",
    "service_uri": "value",
    "template_name": "value",
    "time_zone": "value",
    "topic": "value",
    "topic_urn": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS AddEmailTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    是否成功
  template_id
    integer    邮件模板ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_result": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
