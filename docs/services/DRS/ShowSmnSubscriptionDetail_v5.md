# ShowSmnSubscriptionDetail

任务SMN订阅信息查询。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/smn-subscription-detail`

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
    required    string    path    任务id。
```

## 请求示例

```bash
hcloud DRS ShowSmnSubscriptionDetail/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topic_name
    string    SMN主题名称
  topic_urn
    string    SMN主题的唯一资源标识
  delay_time
    integer    延迟时间，单位秒
  rpo_delay
    integer    RPO延迟时间，单位秒
  rto_delay
    integer    RTO延迟时间，单位秒
  is_alarm_user
    boolean    是否发送告警给订阅用户
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "delay_time": 0,
  "is_alarm_user": true,
  "rpo_delay": 0,
  "rto_delay": 0,
  "topic_name": "xxx",
  "topic_urn": "urn:smn:cn-southwest-244:5237e10fe9aa4ad5b16b6a5245248314:xxx"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.M00261",
  "error_msg": "Invalid project ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
