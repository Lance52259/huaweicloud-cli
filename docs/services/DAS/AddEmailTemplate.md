# AddEmailTemplate

新增邮件模板

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/batch-inspection/email-template`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DAS AddEmailTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS AddEmailTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "datastore_type": "MySQL",
    "email": "test@example.com",
    "group_id": [
      {}
    ],
    "health_rank": [
      {}
    ],
    "inspection_time": "12:00",
    "obs_bucket_name": "obs-bucket-test",
    "send_time": "04:00",
    "service_uri": "https://console.ulanqab.huawei.com/das?locale=zh-cn\u0026region=cn-north-7",
    "template_name": "test_template_name",
    "time_zone": "Asia/Shanghai",
    "topic": "test_topic",
    "topic_urn": "urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:test_topic"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS AddEmailTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
