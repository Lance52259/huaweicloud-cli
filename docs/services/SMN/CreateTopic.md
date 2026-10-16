# CreateTopic

创建Topic，单用户默认配额为3000。高并发场景下，可能会出现Topic数量超过3000仍创建成功的情况，此为正常现象。
接口是幂等的，接口调用返回成功时，若已存在同名的Topic，返回的status code为200，否则返回的status code为201

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notifications/topics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --display_name
    required    string    body    Topic的显示名，推送邮件消息时，作为邮件发件人显示。显示名的长度为192byte或64个中文。默认值为空。
  --name
    required    string    body    创建topic的名字。Topic名称只能包含大写字母、小写字母、数字、-和_，且必须由大写字母、小写字母或数字开头，长度为1到255个字符。
  --enterprise_project_id
    optional    string    body    企业项目ID。非必选参数，当企业项目开关打开时需要传入该参数。
```

## 请求示例

```bash
hcloud SMN CreateTopic --cli-profile=profileName --project_id=value --display_name=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求的唯一标识ID。
  topic_urn
    string    Topic的唯一的资源标识，可通过查询主题列表获取该标识。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085",
  "topic_urn": "urn:smn:regionId:f96188c7ccaf4ffba0c9aa149ab2bd57:test_topic_v2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
