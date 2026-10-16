# ShowMapperDetail

查询映射详情

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/mappers/{{mapper_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --mapper_id
    required    string    path    分类id
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
```

## 请求示例

```bash
hcloud SecMaster ShowMapperDetail/v1 --cli-profile=profileName --project_id=value --mapper_id=value --workspace_id=value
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
  data.name
    string    名称
  data.project_id
    string    映射id
  data.workspace_id
    string    映射id
  data.dataclass_id
    string    映射id
  data.dataclass_name
    string    数据类名称
  data.mapper_type_id
    string    映射id
  data.mapping_id
    string    映射id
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
  data.mapper_field_list.[N].id
    string    映射id
  data.mapper_field_list.[N].project_id
    string    映射id
  data.mapper_field_list.[N].workspace_id
    string    映射id
  data.mapper_field_list.[N].dataclass_id
    string    映射id
  data.mapper_field_list.[N].mapping_id
    string    映射id
  data.mapper_field_list.[N].mapper_id
    string    映射id
  data.mapper_field_list.[N].default_value
    string    默认值
  data.mapper_field_list.[N].target_key
    string    目标字段
  data.mapper_field_list.[N].expression
    string    表达式
  data.mapper_field_list.[N].create_time
    string    创建时间
  data.mapper_field_list.[N].update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "create_time": "2026-01-07T18:12:34.000Z+0800",
    "creator_id": "system",
    "creator_name": "system",
    "dataclass_id": "870692ea-a6b3-3fdd-afc1-84f97aa6b078",
    "dataclass_name": "",
    "id": "189c553c-9681-3566-b5fa-ac2df03185ea",
    "mapper_field_list": [
      {
        "create_time": "2026-01-07T18:12:34.000Z+0800",
        "default_value": "",
        "expression": "{\"transformer\":{\"value\":\"msg.projectId\",\"is_context\":true}}",
        "id": "04afa59f-4466-3ffc-ac45-15f8b6726875",
        "mapper_id": "189c553c-9681-3566-b5fa-ac2df03185ea",
        "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
        "target_key": "data_source.project_id",
        "update_time": "2026-01-07T18:12:34.000Z+0800"
      },
      {
        "create_time": "2026-01-07T18:12:34.000Z+0800",
        "default_value": "",
        "expression": "{\"transformer\":{\"value\":\"Server\",\"is_context\":false}}",
        "id": "06f369b1-78be-3db1-844e-e51c94f56eeb",
        "mapper_id": "189c553c-9681-3566-b5fa-ac2df03185ea",
        "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
        "target_key": "defense_type",
        "update_time": "2026-01-07T18:12:34.000Z+0800"
      }
    ],
    "mapper_type_id": "374f3ad071de46ced7873496cb67ad57",
    "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
    "mapping_info": {
      "built_in": "true",
      "classifier_id": "e623c65d-a4ed-3491-beaa-41e81d48023c",
      "complete_degree": "111",
      "create_time": "2026-01-07T18:12:34.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "data_source": "",
      "dataclass_id": "870692ea-a6b3-3fdd-afc1-84f97aa6b078",
      "dataclass_name": "Alert",
      "description": "mapping_desc",
      "id": "6322b307-5a82-3287-a975-03b620408987",
      "instance_num": "",
      "modifier_id": "",
      "modifier_name": "",
      "name": "mapping_name",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "status": "ENABLED",
      "update_time": "2026-01-07T18:12:34.000Z+0800",
      "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
    },
    "modifier_id": "",
    "modifier_name": "",
    "name": "File Escape Attack",
    "project_id": "15645222e8744afa985c93dab6341da6",
    "update_time": "2026-01-07T18:12:34.000Z+0800",
    "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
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
