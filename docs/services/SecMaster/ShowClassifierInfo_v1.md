# ShowClassifierInfo

查询分类详情

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/classifiers/{{classifier_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --classifier_id
    required    string    path    分类映射id
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
```

## 请求示例

```bash
hcloud SecMaster ShowClassifierInfo/v1 --cli-profile=profileName --project_id=value --classifier_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释**:
    错误码
    **取值范围**:
    不涉及
  message
    string    **参数解释**:
    错误描述
    **取值范围**:
    不涉及
  data.id
    string    映射id
  data.project_id
    string    映射id
  data.workspace_id
    string    映射id
  data.dataclass_id
    string    映射id
  data.dataclass_name
    string    数据类名称
  data.mapping_id
    string    映射id
  data.direct_classifier
    string    是否直接分类
  data.direct_classifier_type_id
    string    映射id
  data.create_time
    string    创建时间
  data.creator_id
    string    创建者id
  data.creator_name
    string    创建者名称
  data.update_time
    string    更新时间
  data.modifier_id
    string    修改者id
  data.modifier_name
    string    修改者名称
  data.mapping_info.id
    string    映射id
  data.mapping_info.name
    string    名称
  data.mapping_info.project_id
    string    映射id
  data.mapping_info.workspace_id
    string    映射id
  data.mapping_info.dataclass_id
    string    映射id
  data.mapping_info.dataclass_name
    string    数据类名称
  data.mapping_info.classifier_id
    string    关联分类ID
  data.mapping_info.status
    string    状态
  data.mapping_info.complete_degree
    string    完成度
  data.mapping_info.instance_num
    string    关联实例数
  data.mapping_info.built_in
    string    是否内置数据
  data.mapping_info.data_source
    string    数据源
  data.mapping_info.description
    string    描述信息
  data.mapping_info.update_time
    string    更新时间
  data.mapping_info.create_time
    string    创建时间
  data.mapping_info.creator_id
    string    创建者id
  data.mapping_info.creator_name
    string    创建者名称
  data.mapping_info.modifier_id
    string    修改者id
  data.mapping_info.modifier_name
    string    修改者名称
  data.classifier_item_list.[N].id
    string    映射id
  data.classifier_item_list.[N].classifier_id
    string    映射id
  data.classifier_item_list.[N].classifier_type_id
    string    映射id
  data.classifier_item_list.[N].mapping_id
    string    映射id
  data.classifier_item_list.[N].classifier_order
    integer    分类优先级
  data.classifier_item_list.[N].expression
    string    表达式
  data.classifier_item_list.[N].create_time
    string    创建时间
  data.classifier_item_list.[N].update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "classifier_item_list": [
      {
        "classifier_order": "0",
        "classifier_type_id": "e573b1ed2979dfe2f85865e4011ba612",
        "create_time": "2026-01-16T21:28:29.000Z+0800",
        "expression": "{\"filter\":{\"logics\":[\"c1\"],\"conditions\":[{\"data\":[\"msg.type.classifier\",\"Equals\",\"Attacker\"],\"name\":\"c1\",\"is_context\":false}]}}",
        "id": "3ef8b8e8-093b-3c08-967e-7fc024944082",
        "update_time": "2026-01-16T21:28:29.000Z+0800"
      },
      {
        "classifier_order": "1",
        "classifier_type_id": "3b822cec3a092c5160717a9628c9ce30",
        "create_time": "2026-01-16T21:28:29.000Z+0800",
        "expression": "{\"filter\":{\"logics\":[\"c1\"],\"conditions\":[{\"data\":[\"msg.type.classifier\",\"Equals\",\"BlackList\"],\"name\":\"c1\",\"is_context\":false}]}}",
        "id": "ff06cee9-5d9b-36a4-800f-48673c0438d4",
        "update_time": "2026-01-16T21:28:29.000Z+0800"
      }
    ],
    "create_time": "2026-01-16T21:28:29.000Z+0800",
    "creator_id": "system",
    "creator_name": "system",
    "dataclass_id": "74ffa242-b515-36d4-8447-f06795a5c511",
    "dataclass_name": "",
    "direct_classifier": "false",
    "direct_classifier_type_id": "",
    "id": "a28f1965-6d85-31a4-8897-65483c80b986",
    "mapping_id": "1338f4e6-4e73-3231-ada8-3cebd8ff1771",
    "mapping_info": {
      "built_in": "true",
      "classifier_id": "a28f1965-6d85-31a4-8897-65483c80b986",
      "complete_degree": "111",
      "create_time": "2026-01-16T21:28:29.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "data_source": "",
      "dataclass_id": "74ffa242-b515-36d4-8447-f06795a5c511",
      "dataclass_name": "Alert",
      "description": "mapping_desc",
      "id": "1338f4e6-4e73-3231-ada8-3cebd8ff1771",
      "instance_num": "",
      "modifier_id": "",
      "modifier_name": "",
      "name": "mapping_name",
      "project_id": "81fee81ab75a48a7b38e6586868688e7",
      "status": "ENABLED",
      "update_time": "2026-01-16T21:28:29.000Z+0800",
      "workspace_id": "79ad711e-ef72-4a5b-8b41-7f519023bb4d"
    },
    "modifier_id": "",
    "modifier_name": "",
    "project_id": "81fee81ab75a48a7b38e6586868688e7",
    "update_time": "2026-01-16T21:28:29.000Z+0800",
    "workspace_id": "79ad711e-ef72-4a5b-8b41-7f519023bb4d"
  },
  "message": ""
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
