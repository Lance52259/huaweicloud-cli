# UpdateMapper

修改单个映射

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/mappers/{{mapper_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --dataclass_id
    required    string    body    映射id
  --id
    required    string    body    映射id
  --classifier.classifier_item_list.[N].classifier_id
    optional    string    body    映射id
  --classifier.classifier_item_list.[N].classifier_order
    optional    integer    body    分类优先级
  --classifier.classifier_item_list.[N].classifier_type_id
    optional    string    body    映射id
  --classifier.classifier_item_list.[N].create_time
    optional    string    body    创建时间
  --classifier.classifier_item_list.[N].expression
    optional    string    body    表达式
  --classifier.classifier_item_list.[N].id
    optional    string    body    映射id
  --classifier.classifier_item_list.[N].mapping_id
    optional    string    body    映射id
  --classifier.classifier_item_list.[N].update_time
    optional    string    body    更新时间
  --classifier.create_time
    optional    string    body    创建时间
  --classifier.creator_id
    optional    string    body    创建者id
  --classifier.creator_name
    optional    string    body    创建者名称
  --classifier.dataclass_id
    optional    string    body    映射id
  --classifier.dataclass_name
    optional    string    body    数据类名称
  --classifier.direct_classifier
    optional    string    body    是否直接分类
  --classifier.direct_classifier_type_id
    optional    string    body    映射id
  --classifier.id
    optional    string    body    映射id
  --classifier.mapping_id
    optional    string    body    映射id
  --classifier.mapping_info.built_in
    optional    string    body    是否内置数据
  --classifier.mapping_info.classifier_id
    optional    string    body    关联分类ID
  --classifier.mapping_info.complete_degree
    optional    string    body    完成度
  --classifier.mapping_info.create_time
    optional    string    body    创建时间
  --classifier.mapping_info.creator_id
    optional    string    body    创建者id
  --classifier.mapping_info.creator_name
    optional    string    body    创建者名称
  --classifier.mapping_info.data_source
    optional    string    body    数据源
  --classifier.mapping_info.dataclass_id
    optional    string    body    映射id
  --classifier.mapping_info.dataclass_name
    optional    string    body    数据类名称
  --classifier.mapping_info.description
    optional    string    body    描述信息
  --classifier.mapping_info.id
    optional    string    body    映射id
  --classifier.mapping_info.instance_num
    optional    string    body    关联实例数
  --classifier.mapping_info.modifier_id
    optional    string    body    修改者id
  --classifier.mapping_info.modifier_name
    optional    string    body    修改者名称
  --classifier.mapping_info.name
    optional    string    body    名称
  --classifier.mapping_info.project_id
    optional    string    body    映射id
  --classifier.mapping_info.status
    optional    string    body    状态
  --classifier.mapping_info.update_time
    optional    string    body    更新时间
  --classifier.mapping_info.workspace_id
    optional    string    body    映射id
  --classifier.modifier_id
    optional    string    body    修改者id
  --classifier.modifier_name
    optional    string    body    修改者名称
  --classifier.project_id
    optional    string    body    映射id
  --classifier.update_time
    optional    string    body    更新时间
  --classifier.workspace_id
    optional    string    body    映射id
  --create_time
    optional    string    body    创建时间
  --creator_id
    optional    string    body    创建者id
  --creator_name
    optional    string    body    创建者名称
  --data_source
    optional    string    body    数据源
  --description
    optional    string    body    描述信息
  --mapper.create_time
    optional    string    body    创建时间
  --mapper.creator_id
    optional    string    body    创建者id
  --mapper.creator_name
    optional    string    body    创建者名称
  --mapper.dataclass_id
    optional    string    body    映射id
  --mapper.dataclass_name
    optional    string    body    数据类名称
  --mapper.id
    optional    string    body    映射id
  --mapper.mapper_field_list.[N].create_time
    optional    string    body    创建时间
  --mapper.mapper_field_list.[N].dataclass_id
    optional    string    body    映射id
  --mapper.mapper_field_list.[N].default_value
    optional    string    body    默认值
  --mapper.mapper_field_list.[N].expression
    optional    string    body    表达式
  --mapper.mapper_field_list.[N].id
    optional    string    body    映射id
  --mapper.mapper_field_list.[N].mapper_id
    optional    string    body    映射id
  --mapper.mapper_field_list.[N].mapping_id
    optional    string    body    映射id
  --mapper.mapper_field_list.[N].project_id
    optional    string    body    映射id
  --mapper.mapper_field_list.[N].target_key
    optional    string    body    目标字段
  --mapper.mapper_field_list.[N].update_time
    optional    string    body    更新时间
  --mapper.mapper_field_list.[N].workspace_id
    optional    string    body    映射id
  --mapper.mapper_type_id
    optional    string    body    映射id
  --mapper.mapping_id
    optional    string    body    映射id
  --mapper.mapping_info.built_in
    optional    string    body    是否内置数据
  --mapper.mapping_info.classifier_id
    optional    string    body    关联分类ID
  --mapper.mapping_info.complete_degree
    optional    string    body    完成度
  --mapper.mapping_info.create_time
    optional    string    body    创建时间
  --mapper.mapping_info.creator_id
    optional    string    body    创建者id
  --mapper.mapping_info.creator_name
    optional    string    body    创建者名称
  --mapper.mapping_info.data_source
    optional    string    body    数据源
  --mapper.mapping_info.dataclass_id
    optional    string    body    映射id
  --mapper.mapping_info.dataclass_name
    optional    string    body    数据类名称
  --mapper.mapping_info.description
    optional    string    body    描述信息
  --mapper.mapping_info.id
    optional    string    body    映射id
  --mapper.mapping_info.instance_num
    optional    string    body    关联实例数
  --mapper.mapping_info.modifier_id
    optional    string    body    修改者id
  --mapper.mapping_info.modifier_name
    optional    string    body    修改者名称
  --mapper.mapping_info.name
    optional    string    body    名称
  --mapper.mapping_info.project_id
    optional    string    body    映射id
  --mapper.mapping_info.status
    optional    string    body    状态
  --mapper.mapping_info.update_time
    optional    string    body    更新时间
  --mapper.mapping_info.workspace_id
    optional    string    body    映射id
  --mapper.modifier_id
    optional    string    body    修改者id
  --mapper.modifier_name
    optional    string    body    修改者名称
  --mapper.name
    optional    string    body    名称
  --mapper.project_id
    optional    string    body    映射id
  --mapper.update_time
    optional    string    body    更新时间
  --mapper.workspace_id
    optional    string    body    映射id
  --modifier_id
    optional    string    body    修改者id
  --modifier_name
    optional    string    body    修改者名称
  --name
    optional    string    body    名称
  --project_id
    optional    string    body    映射id
  --status
    optional    string    body    状态(enabled，disabled)
  --update_time
    optional    string    body    更新时间
  --workspace_id
    optional    string    body    映射id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateMapper/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateMapper/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "classifier": {
      "classifier_item_list": [
        {
          "classifier_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "classifier_order": 3,
          "classifier_type_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "create_time": "2022-06-16T10:37:50Z+0800",
          "expression": "{\"filter\":{\"conditions\":[{\"name\":\"c1\",\"data\":[\"title\",\"==\",\"xxxx\"],\"is_context\":false}],\"logics\":[\"title\"]}}javascript:void(0);",
          "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "mapping_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "update_time": "2022-06-16T10:37:50Z+0800"
        }
      ],
      "create_time": "2022-06-16T10:37:50Z+0800",
      "creator_id": "r00000001",
      "creator_name": "r00000001",
      "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "dataclass_name": "Indicator",
      "direct_classifier": "false",
      "direct_classifier_type_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "mapping_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "mapping_info": {
        "built_in": "true",
        "classifier_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "complete_degree": "YYY",
        "create_time": "2022-06-16T10:37:50Z+0800",
        "creator_id": "r00000001",
        "creator_name": "r00000001",
        "data_source": "CFW",
        "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "dataclass_name": "Indicator",
        "description": "description",
        "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "instance_num": "0",
        "modifier_id": "r00000001",
        "modifier_name": "r00000001",
        "name": "test_create",
        "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "status": "enabled",
        "update_time": "2022-06-16T10:37:50Z+0800",
        "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
      },
      "modifier_id": "r00000001",
      "modifier_name": "r00000001",
      "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "update_time": "2022-06-16T10:37:50Z+0800",
      "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
    },
    "create_time": "2022-06-16T10:37:50Z+0800",
    "creator_id": "r00000001",
    "creator_name": "r00000001",
    "data_source": "CFW",
    "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "description": "description",
    "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "mapper": {
      "create_time": "2022-06-16T10:37:50Z+0800",
      "creator_id": "r00000001",
      "creator_name": "r00000001",
      "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "dataclass_name": "Indicator",
      "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "mapper_field_list": [
        {
          "create_time": "2022-06-16T10:37:50Z+0800",
          "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "default_value": "alert",
          "expression": "{\"filter\":{\"conditions\":[{\"name\":\"c1\",\"data\":[\"title\",\"==\",\"xxxx\"],\"is_context\":false}],\"logics\":[\"title\"]}}javascript:void(0);",
          "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "mapper_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "mapping_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "target_key": "alert",
          "update_time": "2022-06-16T10:37:50Z+0800",
          "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
        }
      ],
      "mapper_type_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "mapping_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "mapping_info": {
        "built_in": "true",
        "classifier_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "complete_degree": "YYY",
        "create_time": "2022-06-16T10:37:50Z+0800",
        "creator_id": "r00000001",
        "creator_name": "r00000001",
        "data_source": "CFW",
        "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "dataclass_name": "Indicator",
        "description": "description",
        "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "instance_num": "0",
        "modifier_id": "r00000001",
        "modifier_name": "r00000001",
        "name": "test_create",
        "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "status": "enabled",
        "update_time": "2022-06-16T10:37:50Z+0800",
        "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
      },
      "modifier_id": "r00000001",
      "modifier_name": "r00000001",
      "name": "test_create",
      "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "update_time": "2022-06-16T10:37:50Z+0800",
      "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
    },
    "modifier_id": "r00000001",
    "modifier_name": "r00000001",
    "name": "test_create",
    "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "status": "enabled",
    "update_time": "2022-06-16T10:37:50Z+0800",
    "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
  },
  "path": {
    "mapper_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateMapper/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  data.data_source
    string    数据源
  data.status
    string    状态(enabled，disabled)
  data.description
    string    描述信息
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
  data.mapper.id
    string    映射id
  data.mapper.name
    string    名称
  data.mapper.project_id
    string    映射id
  data.mapper.workspace_id
    string    映射id
  data.mapper.dataclass_id
    string    映射id
  data.mapper.dataclass_name
    string    数据类名称
  data.mapper.mapper_type_id
    string    映射id
  data.mapper.mapping_id
    string    映射id
  data.mapper.mapping_info.id
    string    映射id
  data.mapper.mapping_info.name
    string    名称
  data.mapper.mapping_info.project_id
    string    映射id
  data.mapper.mapping_info.workspace_id
    string    映射id
  data.mapper.mapping_info.dataclass_id
    string    映射id
  data.mapper.mapping_info.dataclass_name
    string    数据类名称
  data.mapper.mapping_info.classifier_id
    string    关联分类ID
  data.mapper.mapping_info.status
    string    状态
  data.mapper.mapping_info.complete_degree
    string    完成度
  data.mapper.mapping_info.instance_num
    string    关联实例数
  data.mapper.mapping_info.built_in
    string    是否内置数据
  data.mapper.mapping_info.data_source
    string    数据源
  data.mapper.mapping_info.description
    string    描述信息
  data.mapper.mapping_info.update_time
    string    更新时间
  data.mapper.mapping_info.create_time
    string    创建时间
  data.mapper.mapping_info.creator_id
    string    创建者id
  data.mapper.mapping_info.creator_name
    string    创建者名称
  data.mapper.mapping_info.modifier_id
    string    修改者id
  data.mapper.mapping_info.modifier_name
    string    修改者名称
  data.mapper.create_time
    string    创建时间
  data.mapper.creator_id
    string    创建者id
  data.mapper.creator_name
    string    创建者名称
  data.mapper.update_time
    string    更新时间
  data.mapper.modifier_id
    string    修改者id
  data.mapper.modifier_name
    string    修改者名称
  data.mapper.mapper_field_list.[N].id
    string    映射id
  data.mapper.mapper_field_list.[N].project_id
    string    映射id
  data.mapper.mapper_field_list.[N].workspace_id
    string    映射id
  data.mapper.mapper_field_list.[N].dataclass_id
    string    映射id
  data.mapper.mapper_field_list.[N].mapping_id
    string    映射id
  data.mapper.mapper_field_list.[N].mapper_id
    string    映射id
  data.mapper.mapper_field_list.[N].default_value
    string    默认值
  data.mapper.mapper_field_list.[N].target_key
    string    目标字段
  data.mapper.mapper_field_list.[N].expression
    string    表达式
  data.mapper.mapper_field_list.[N].create_time
    string    创建时间
  data.mapper.mapper_field_list.[N].update_time
    string    更新时间
  data.classifier.id
    string    映射id
  data.classifier.project_id
    string    映射id
  data.classifier.workspace_id
    string    映射id
  data.classifier.dataclass_id
    string    映射id
  data.classifier.dataclass_name
    string    数据类名称
  data.classifier.mapping_id
    string    映射id
  data.classifier.direct_classifier
    string    是否直接分类
  data.classifier.direct_classifier_type_id
    string    映射id
  data.classifier.create_time
    string    创建时间
  data.classifier.creator_id
    string    创建者id
  data.classifier.creator_name
    string    创建者名称
  data.classifier.update_time
    string    更新时间
  data.classifier.modifier_id
    string    修改者id
  data.classifier.modifier_name
    string    修改者名称
  data.classifier.mapping_info.id
    string    映射id
  data.classifier.mapping_info.name
    string    名称
  data.classifier.mapping_info.project_id
    string    映射id
  data.classifier.mapping_info.workspace_id
    string    映射id
  data.classifier.mapping_info.dataclass_id
    string    映射id
  data.classifier.mapping_info.dataclass_name
    string    数据类名称
  data.classifier.mapping_info.classifier_id
    string    关联分类ID
  data.classifier.mapping_info.status
    string    状态
  data.classifier.mapping_info.complete_degree
    string    完成度
  data.classifier.mapping_info.instance_num
    string    关联实例数
  data.classifier.mapping_info.built_in
    string    是否内置数据
  data.classifier.mapping_info.data_source
    string    数据源
  data.classifier.mapping_info.description
    string    描述信息
  data.classifier.mapping_info.update_time
    string    更新时间
  data.classifier.mapping_info.create_time
    string    创建时间
  data.classifier.mapping_info.creator_id
    string    创建者id
  data.classifier.mapping_info.creator_name
    string    创建者名称
  data.classifier.mapping_info.modifier_id
    string    修改者id
  data.classifier.mapping_info.modifier_name
    string    修改者名称
  data.classifier.classifier_item_list.[N].id
    string    映射id
  data.classifier.classifier_item_list.[N].classifier_id
    string    映射id
  data.classifier.classifier_item_list.[N].classifier_type_id
    string    映射id
  data.classifier.classifier_item_list.[N].mapping_id
    string    映射id
  data.classifier.classifier_item_list.[N].classifier_order
    integer    分类优先级
  data.classifier.classifier_item_list.[N].expression
    string    表达式
  data.classifier.classifier_item_list.[N].create_time
    string    创建时间
  data.classifier.classifier_item_list.[N].update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "data_source": "CFW",
    "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "description": "description",
    "id": "96cc63b3-3f8f-4798-be2c-9f3930c14e29",
    "mapper": {
      "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "id": "59adc124-4f31-4dd9-b8b7-740309d9cce7",
      "mapper_field_list": [
        {
          "default_value": "alert",
          "expression": "{\"filter\":{\"conditions\":[{\"name\":\"c1\",\"data\":[\"title\",\"==\",\"xxxx\"],\"is_context\":false}],\"logics\":[\"title\"]}}javascript:void(0);",
          "target_key": "alert"
        }
      ],
      "mapper_type_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "name": "Updatemapper",
      "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
    },
    "name": "Update",
    "project_id": "81fee81ab75a48a7b38e6586868688e7",
    "status": "enabled",
    "workspace_id": "70689d1c-e953-458e-8807-6f0b2a789ee9"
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
