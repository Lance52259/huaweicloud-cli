# ListEmailTemplate

查询邮件模板列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/batch-inspection/email-template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datastore_type
    required    string    query    数据库类型。支持MySQL、TaurusDB、GaussDB、MariaDB。
  --limit
    optional    integer    query    每页记录数
  --offset
    optional    integer    query    偏移量
```

## 请求示例

```bash
hcloud DAS ListEmailTemplate --cli-profile=profileName --project_id=value --datastore_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  email_template_list.[N].template_id
    integer    邮件模板ID
  email_template_list.[N].template_name
    string    邮件模板名称
  email_template_list.[N].datastore_type
    string    数据库类型
  email_template_list.[N].group_id.[N]
    array<integer>    实例组ID列表
  email_template_list.[N].health_rank.[N]
    array<string>    健康等级列表
  email_template_list.[N].email
    string    邮箱地址
  email_template_list.[N].topic
    string    主题名称
  email_template_list.[N].topic_urn
    string    主题标识符
  email_template_list.[N].obs_bucket_name
    string    OBS桶名
  email_template_list.[N].inspection_time
    string    诊断时间，12:00-12:00（默认）或00:00-00:00
  email_template_list.[N].send_time
    string    发送时间
  email_template_list.[N].time_zone
    string    时区
  email_template_list.[N].update_at
    integer    更新时间
  email_template_list.[N].user_id
    string    最后修改人
  email_template_list.[N].status
    integer    邮件模板状态（0-未启用 1-启用 2-删除）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "email_template_list": [
    {
      "datastore_type": "MySQL",
      "email": "test@example.com",
      "group_id": [
        10
      ],
      "health_rank": [
        "dangerous"
      ],
      "inspection_time": "12:00",
      "obs_bucket_name": "obs-bucket-test",
      "send_time": "04:00",
      "status": 0,
      "template_id": 10,
      "template_name": "test_template_name",
      "time_zone": "Asia/Shanghai",
      "topic": "test_topic",
      "topic_urn": "urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:test_topic",
      "update_at": 0,
      "user_id": "string"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
