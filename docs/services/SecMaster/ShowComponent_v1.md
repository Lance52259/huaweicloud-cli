# ShowComponent

查询插件详细信息

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/components/{{component_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --component_id
    required    string    path    插件id
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
```

## 请求示例

```bash
hcloud SecMaster ShowComponent/v1 --cli-profile=profileName --project_id=value --component_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释**:
    响应的返回码
    **约束限制**:
    不涉及
  message
    string    **参数解释**:
    响应的错误信息
    **约束限制**:
    不涉及
  success
    boolean    **参数解释**:
    是否响应成功
    **约束限制**:
    不涉及
  request_id
    string    **参数解释**:
    请求id
    **约束限制**:
    不涉及
  data.id
    string    插件ID
  data.name
    string    插件名称
  data.dev_language
    string    插件的实现语言
  data.dev_language_version
    string    插件的实现语言版本
  data.alliance_id
    string    插件集ID
  data.alliance_name
    string    插件集名称
  data.description
    string    插件描述
  data.logo
    string    插件图标
  data.label
    string    插件的标签信息
  data.create_time
    string    创建时间
  data.update_time
    string    更新时间
  data.creator_id
    string    创建者ID
  data.creator_name
    string    创建者名称
  data.modifier_id
    string    修改者ID
  data.modifier_name
    string    修改者名称
  data.operation_history.[N].operation_name
    string    操作
  data.operation_history.[N].operation_time
    string    时间点
  data.versions.[N].id
    string    版本ID
  data.versions.[N].version_num
    string    版本号
  data.versions.[N].version_desc
    string    版本描述
  data.versions.[N].status
    string    状态
  data.versions.[N].package_name
    string    插件所属包
  data.versions.[N].component_attachment_id
    string    插件的附件id
  data.versions.[N].sub_version_id
    string    订阅版本id
  data.versions.[N].connection_config
    string    操作连接配置List
  data.component_type
    string    插件类型，subscribe/custom/system，对应订阅/自定义开发/系统内置
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "alliance_id": "345b3a6c-0d03-40cd-bae4-88b64984743c",
    "alliance_name": "demo_alliance",
    "component_type": "system",
    "create_time": "2024-06-19T19:29:02.000Z+0800",
    "creator_name": "system",
    "description": "demo_description",
    "dev_language": "Python",
    "dev_language_version": "3.7",
    "id": "ffe64aa4-6cab-4fc0-9cf0-bb2368a64b48",
    "label": "CLOUD_SERVICE",
    "logo": "demo_log",
    "name": "WAF",
    "operation_history": [
      {
        "operation_name": "Init built-in plug-in",
        "operation_time": "2025-06-30T20:01:33.000Z+0800"
      }
    ],
    "update_time": "2024-06-19T19:29:02.000Z+0800",
    "versions": [
      {
        "component_attachment_id": "730f9679-ba01-4940-8e8d-ae034b5cb6db",
        "connection_config": "[{\"default_value\":\"\",\"description\":\"userName\",\"extra\":\"\",\"key\":\"userName\",\"name\":\"userName\",\"readonly\":false,\"required\":false,\"type\":\"String\",\"value\":null}]",
        "id": "181ea750-645c-4515-b78f-76162dab9976",
        "package_name": "com.soar.ext.app.httpplugin",
        "status": "publish",
        "sub_version_id": "181ea750-645c-4515-b78f-76162dab9976",
        "version_desc": "0.0.1",
        "version_num": "0.0.1"
      }
    ]
  },
  "message": "message",
  "request_id": "xxxxxx",
  "success": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
