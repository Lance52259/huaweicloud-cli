# ListComponents

查询插件定义列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/components`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --limit
    optional    integer    query    **参数解释：**
    数据量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud SecMaster ListComponents/v1 --cli-profile=profileName --project_id=value --workspace_id=value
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
  total
    integer    **参数解释**:
    数据总条数
    **约束限制**:
    不涉及
  size
    integer    **参数解释**:
    当前页大小
    **约束限制**:
    不涉及
  page
    integer    **参数解释**:
    当前页码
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
  data.[N].id
    string    插件ID
  data.[N].name
    string    插件名称
  data.[N].dev_language
    string    插件的实现语言
  data.[N].dev_language_version
    string    插件的实现语言版本
  data.[N].alliance_id
    string    插件集ID
  data.[N].alliance_name
    string    插件集名称
  data.[N].description
    string    插件描述
  data.[N].logo
    string    插件图标
  data.[N].label
    string    插件的标签信息
  data.[N].create_time
    string    创建时间
  data.[N].update_time
    string    更新时间
  data.[N].creator_id
    string    创建者ID
  data.[N].creator_name
    string    创建者名称
  data.[N].modifier_id
    string    修改者ID
  data.[N].modifier_name
    string    修改者名称
  data.[N].operation_history.[N].operation_name
    string    操作
  data.[N].operation_history.[N].operation_time
    string    时间点
  data.[N].versions.[N].id
    string    版本ID
  data.[N].versions.[N].version_num
    string    版本号
  data.[N].versions.[N].version_desc
    string    版本描述
  data.[N].versions.[N].status
    string    状态
  data.[N].versions.[N].package_name
    string    插件所属包
  data.[N].versions.[N].component_attachment_id
    string    插件的附件id
  data.[N].versions.[N].sub_version_id
    string    订阅版本id
  data.[N].versions.[N].connection_config
    string    操作连接配置List
  data.[N].component_type
    string    插件类型，subscribe/custom/system，对应订阅/自定义开发/系统内置
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": [
    {
      "alliance_id": "345b3a6c-0d03-40cd-bae4-88b64984743c",
      "alliance_name": "demo_alliance",
      "component_type": "system",
      "create_time": "2024-06-19T19:29:02.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "description": "demo_description",
      "dev_language": "Python",
      "dev_language_version": "3.7",
      "id": "ffe64aa4-6cab-4fc0-9cf0-bb2368a64b48",
      "label": "CLOUD_SERVICE",
      "logo": "demo_log",
      "modifier_id": "system",
      "modifier_name": "system",
      "name": "WAF",
      "operation_history": [],
      "update_time": "2024-06-19T19:29:02.000Z+0800",
      "versions": [
        {
          "id": "cf4caa8c-f390-4b9e-a911-f5fc27277705",
          "status": "publish",
          "sub_version_id": "cf4caa8c-f390-4b9e-a911-f5fc27277705",
          "version_num": "0.0.1"
        }
      ]
    }
  ],
  "message": "message",
  "page": 1,
  "request_id": "",
  "size": 10,
  "success": true,
  "total": 1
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
