# UpdateClassifier

修改分类

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/classifiers/{{classifier_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --data_source
    required    string    body    数据源
  --dataclass_id
    required    string    body    映射id
  --description
    required    string    body    描述信息
  --id
    required    string    body    映射id
  --name
    required    string    body    名称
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
  --mapper.classifier.classifier_item_list.[N].classifier_id
    optional    string    body    映射id
  --mapper.classifier.classifier_item_list.[N].classifier_order
    optional    integer    body    分类优先级
  --mapper.classifier.classifier_item_list.[N].classifier_type_id
    optional    string    body    映射id
  --mapper.classifier.classifier_item_list.[N].create_time
    optional    string    body    创建时间
  --mapper.classifier.classifier_item_list.[N].expression
    optional    string    body    表达式
  --mapper.classifier.classifier_item_list.[N].id
    optional    string    body    映射id
  --mapper.classifier.classifier_item_list.[N].mapping_id
    optional    string    body    映射id
  --mapper.classifier.classifier_item_list.[N].update_time
    optional    string    body    更新时间
  --mapper.classifier.create_time
    optional    string    body    创建时间
  --mapper.classifier.creator_id
    optional    string    body    创建者id
  --mapper.classifier.creator_name
    optional    string    body    创建者名称
  --mapper.classifier.dataclass_id
    optional    string    body    映射id
  --mapper.classifier.dataclass_name
    optional    string    body    数据类名称
  --mapper.classifier.direct_classifier
    optional    string    body    是否直接分类
  --mapper.classifier.direct_classifier_type_id
    optional    string    body    映射id
  --mapper.classifier.id
    optional    string    body    映射id
  --mapper.classifier.mapping_id
    optional    string    body    映射id
  --mapper.classifier.mapping_info.built_in
    optional    string    body    是否内置数据
  --mapper.classifier.mapping_info.classifier_id
    optional    string    body    关联分类ID
  --mapper.classifier.mapping_info.complete_degree
    optional    string    body    完成度
  --mapper.classifier.mapping_info.create_time
    optional    string    body    创建时间
  --mapper.classifier.mapping_info.creator_id
    optional    string    body    创建者id
  --mapper.classifier.mapping_info.creator_name
    optional    string    body    创建者名称
  --mapper.classifier.mapping_info.data_source
    optional    string    body    数据源
  --mapper.classifier.mapping_info.dataclass_id
    optional    string    body    映射id
  --mapper.classifier.mapping_info.dataclass_name
    optional    string    body    数据类名称
  --mapper.classifier.mapping_info.description
    optional    string    body    描述信息
  --mapper.classifier.mapping_info.id
    optional    string    body    映射id
  --mapper.classifier.mapping_info.instance_num
    optional    string    body    关联实例数
  --mapper.classifier.mapping_info.modifier_id
    optional    string    body    修改者id
  --mapper.classifier.mapping_info.modifier_name
    optional    string    body    修改者名称
  --mapper.classifier.mapping_info.name
    optional    string    body    名称
  --mapper.classifier.mapping_info.project_id
    optional    string    body    映射id
  --mapper.classifier.mapping_info.status
    optional    string    body    状态
  --mapper.classifier.mapping_info.update_time
    optional    string    body    更新时间
  --mapper.classifier.mapping_info.workspace_id
    optional    string    body    映射id
  --mapper.classifier.modifier_id
    optional    string    body    修改者id
  --mapper.classifier.modifier_name
    optional    string    body    修改者名称
  --mapper.classifier.project_id
    optional    string    body    映射id
  --mapper.classifier.update_time
    optional    string    body    更新时间
  --mapper.classifier.workspace_id
    optional    string    body    映射id
  --mapper.create_time
    optional    string    body    创建时间
  --mapper.creator_id
    optional    string    body    创建者id
  --mapper.creator_name
    optional    string    body    创建者名称
  --mapper.data_source
    optional    string    body    数据源
  --mapper.dataclass_id
    optional    string    body    映射id
  --mapper.description
    optional    string    body    描述信息
  --mapper.id
    optional    string    body    映射id
  --mapper.mapper.create_time
    optional    string    body    创建时间
  --mapper.mapper.creator_id
    optional    string    body    创建者id
  --mapper.mapper.creator_name
    optional    string    body    创建者名称
  --mapper.mapper.dataclass_id
    optional    string    body    映射id
  --mapper.mapper.dataclass_name
    optional    string    body    数据类名称
  --mapper.mapper.id
    optional    string    body    映射id
  --mapper.mapper.mapper_field_list.[N].create_time
    optional    string    body    创建时间
  --mapper.mapper.mapper_field_list.[N].dataclass_id
    optional    string    body    映射id
  --mapper.mapper.mapper_field_list.[N].default_value
    optional    string    body    默认值
  --mapper.mapper.mapper_field_list.[N].expression
    optional    string    body    表达式
  --mapper.mapper.mapper_field_list.[N].id
    optional    string    body    映射id
  --mapper.mapper.mapper_field_list.[N].mapper_id
    optional    string    body    映射id
  --mapper.mapper.mapper_field_list.[N].mapping_id
    optional    string    body    映射id
  --mapper.mapper.mapper_field_list.[N].project_id
    optional    string    body    映射id
  --mapper.mapper.mapper_field_list.[N].target_key
    optional    string    body    目标字段
  --mapper.mapper.mapper_field_list.[N].update_time
    optional    string    body    更新时间
  --mapper.mapper.mapper_field_list.[N].workspace_id
    optional    string    body    映射id
  --mapper.mapper.mapper_type_id
    optional    string    body    映射id
  --mapper.mapper.mapping_id
    optional    string    body    映射id
  --mapper.mapper.mapping_info.built_in
    optional    string    body    是否内置数据
  --mapper.mapper.mapping_info.classifier_id
    optional    string    body    关联分类ID
  --mapper.mapper.mapping_info.complete_degree
    optional    string    body    完成度
  --mapper.mapper.mapping_info.create_time
    optional    string    body    创建时间
  --mapper.mapper.mapping_info.creator_id
    optional    string    body    创建者id
  --mapper.mapper.mapping_info.creator_name
    optional    string    body    创建者名称
  --mapper.mapper.mapping_info.data_source
    optional    string    body    数据源
  --mapper.mapper.mapping_info.dataclass_id
    optional    string    body    映射id
  --mapper.mapper.mapping_info.dataclass_name
    optional    string    body    数据类名称
  --mapper.mapper.mapping_info.description
    optional    string    body    描述信息
  --mapper.mapper.mapping_info.id
    optional    string    body    映射id
  --mapper.mapper.mapping_info.instance_num
    optional    string    body    关联实例数
  --mapper.mapper.mapping_info.modifier_id
    optional    string    body    修改者id
  --mapper.mapper.mapping_info.modifier_name
    optional    string    body    修改者名称
  --mapper.mapper.mapping_info.name
    optional    string    body    名称
  --mapper.mapper.mapping_info.project_id
    optional    string    body    映射id
  --mapper.mapper.mapping_info.status
    optional    string    body    状态
  --mapper.mapper.mapping_info.update_time
    optional    string    body    更新时间
  --mapper.mapper.mapping_info.workspace_id
    optional    string    body    映射id
  --mapper.mapper.modifier_id
    optional    string    body    修改者id
  --mapper.mapper.modifier_name
    optional    string    body    修改者名称
  --mapper.mapper.name
    optional    string    body    名称
  --mapper.mapper.project_id
    optional    string    body    映射id
  --mapper.mapper.update_time
    optional    string    body    更新时间
  --mapper.mapper.workspace_id
    optional    string    body    映射id
  --mapper.modifier_id
    optional    string    body    修改者id
  --mapper.modifier_name
    optional    string    body    修改者名称
  --mapper.name
    optional    string    body    名称
  --mapper.project_id
    optional    string    body    映射id
  --mapper.status
    optional    string    body    状态(enabled，disabled)
  --mapper.update_time
    optional    string    body    更新时间
  --mapper.workspace_id
    optional    string    body    映射id
  --project_id
    optional    string    body    **参数解释：**
    项目ID，用于明确项目归属，配置后可通过该ID查询项目下资产，可以通过调用API获取，也可以从控制台获取。[获取项目ID](secmaster_03_0014.xml)
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --workspace_id
    optional    string    body    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdateClassifier/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateClassifier/v1 --skeleton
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
    "data_source": "CFW",
    "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "description": "description",
    "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "mapper": {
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
    "name": "test_create",
    "project_id": "string",
    "workspace_id": "string"
  },
  "path": {
    "classifier_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdateClassifier/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    **参数解释：**
    项目ID，用于明确项目归属，配置后可通过该ID查询项目下资产，可以通过调用API获取，也可以从控制台获取。[获取项目ID](secmaster_03_0014.xml)
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  data.workspace_id
    string    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  data.dataclass_id
    string    映射id
  data.data_source
    string    数据源
  data.description
    string    描述信息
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
  data.mapper.data_source
    string    数据源
  data.mapper.status
    string    状态(enabled，disabled)
  data.mapper.description
    string    描述信息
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
  data.mapper.mapper.id
    string    映射id
  data.mapper.mapper.name
    string    名称
  data.mapper.mapper.project_id
    string    映射id
  data.mapper.mapper.workspace_id
    string    映射id
  data.mapper.mapper.dataclass_id
    string    映射id
  data.mapper.mapper.dataclass_name
    string    数据类名称
  data.mapper.mapper.mapper_type_id
    string    映射id
  data.mapper.mapper.mapping_id
    string    映射id
  data.mapper.mapper.mapping_info.id
    string    映射id
  data.mapper.mapper.mapping_info.name
    string    名称
  data.mapper.mapper.mapping_info.project_id
    string    映射id
  data.mapper.mapper.mapping_info.workspace_id
    string    映射id
  data.mapper.mapper.mapping_info.dataclass_id
    string    映射id
  data.mapper.mapper.mapping_info.dataclass_name
    string    数据类名称
  data.mapper.mapper.mapping_info.classifier_id
    string    关联分类ID
  data.mapper.mapper.mapping_info.status
    string    状态
  data.mapper.mapper.mapping_info.complete_degree
    string    完成度
  data.mapper.mapper.mapping_info.instance_num
    string    关联实例数
  data.mapper.mapper.mapping_info.built_in
    string    是否内置数据
  data.mapper.mapper.mapping_info.data_source
    string    数据源
  data.mapper.mapper.mapping_info.description
    string    描述信息
  data.mapper.mapper.mapping_info.update_time
    string    更新时间
  data.mapper.mapper.mapping_info.create_time
    string    创建时间
  data.mapper.mapper.mapping_info.creator_id
    string    创建者id
  data.mapper.mapper.mapping_info.creator_name
    string    创建者名称
  data.mapper.mapper.mapping_info.modifier_id
    string    修改者id
  data.mapper.mapper.mapping_info.modifier_name
    string    修改者名称
  data.mapper.mapper.create_time
    string    创建时间
  data.mapper.mapper.creator_id
    string    创建者id
  data.mapper.mapper.creator_name
    string    创建者名称
  data.mapper.mapper.update_time
    string    更新时间
  data.mapper.mapper.modifier_id
    string    修改者id
  data.mapper.mapper.modifier_name
    string    修改者名称
  data.mapper.mapper.mapper_field_list.[N].id
    string    映射id
  data.mapper.mapper.mapper_field_list.[N].project_id
    string    映射id
  data.mapper.mapper.mapper_field_list.[N].workspace_id
    string    映射id
  data.mapper.mapper.mapper_field_list.[N].dataclass_id
    string    映射id
  data.mapper.mapper.mapper_field_list.[N].mapping_id
    string    映射id
  data.mapper.mapper.mapper_field_list.[N].mapper_id
    string    映射id
  data.mapper.mapper.mapper_field_list.[N].default_value
    string    默认值
  data.mapper.mapper.mapper_field_list.[N].target_key
    string    目标字段
  data.mapper.mapper.mapper_field_list.[N].expression
    string    表达式
  data.mapper.mapper.mapper_field_list.[N].create_time
    string    创建时间
  data.mapper.mapper.mapper_field_list.[N].update_time
    string    更新时间
  data.mapper.classifier.id
    string    映射id
  data.mapper.classifier.project_id
    string    映射id
  data.mapper.classifier.workspace_id
    string    映射id
  data.mapper.classifier.dataclass_id
    string    映射id
  data.mapper.classifier.dataclass_name
    string    数据类名称
  data.mapper.classifier.mapping_id
    string    映射id
  data.mapper.classifier.direct_classifier
    string    是否直接分类
  data.mapper.classifier.direct_classifier_type_id
    string    映射id
  data.mapper.classifier.create_time
    string    创建时间
  data.mapper.classifier.creator_id
    string    创建者id
  data.mapper.classifier.creator_name
    string    创建者名称
  data.mapper.classifier.update_time
    string    更新时间
  data.mapper.classifier.modifier_id
    string    修改者id
  data.mapper.classifier.modifier_name
    string    修改者名称
  data.mapper.classifier.mapping_info.id
    string    映射id
  data.mapper.classifier.mapping_info.name
    string    名称
  data.mapper.classifier.mapping_info.project_id
    string    映射id
  data.mapper.classifier.mapping_info.workspace_id
    string    映射id
  data.mapper.classifier.mapping_info.dataclass_id
    string    映射id
  data.mapper.classifier.mapping_info.dataclass_name
    string    数据类名称
  data.mapper.classifier.mapping_info.classifier_id
    string    关联分类ID
  data.mapper.classifier.mapping_info.status
    string    状态
  data.mapper.classifier.mapping_info.complete_degree
    string    完成度
  data.mapper.classifier.mapping_info.instance_num
    string    关联实例数
  data.mapper.classifier.mapping_info.built_in
    string    是否内置数据
  data.mapper.classifier.mapping_info.data_source
    string    数据源
  data.mapper.classifier.mapping_info.description
    string    描述信息
  data.mapper.classifier.mapping_info.update_time
    string    更新时间
  data.mapper.classifier.mapping_info.create_time
    string    创建时间
  data.mapper.classifier.mapping_info.creator_id
    string    创建者id
  data.mapper.classifier.mapping_info.creator_name
    string    创建者名称
  data.mapper.classifier.mapping_info.modifier_id
    string    修改者id
  data.mapper.classifier.mapping_info.modifier_name
    string    修改者名称
  data.mapper.classifier.classifier_item_list.[N].id
    string    映射id
  data.mapper.classifier.classifier_item_list.[N].classifier_id
    string    映射id
  data.mapper.classifier.classifier_item_list.[N].classifier_type_id
    string    映射id
  data.mapper.classifier.classifier_item_list.[N].mapping_id
    string    映射id
  data.mapper.classifier.classifier_item_list.[N].classifier_order
    integer    分类优先级
  data.mapper.classifier.classifier_item_list.[N].expression
    string    表达式
  data.mapper.classifier.classifier_item_list.[N].create_time
    string    创建时间
  data.mapper.classifier.classifier_item_list.[N].update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "classifier": {
      "classifier_item_list": [
        {
          "classifier_order": "0",
          "classifier_type_id": "23f48a58c5b2fbb037c2162846076cd0",
          "expression": "{\"filter\":{\"logics\":[\"general-classify-field-0\"],\"conditions\":[{\"data\":[\"ops.csvc\",\"Equals\",\"secmaster\"],\"name\":\"general-classify-field-0\",\"is_contxt\":true}]},\"transformer\":{},\"pre_filter\":{}}"
        }
      ],
      "dataclass_id": "",
      "direct_classifier": "false",
      "direct_classifier_type_id": "",
      "id": "4e47a0f5-60c8-4999-afc4-e595bd5de041",
      "mapping_id": "",
      "project_id": "",
      "workspace_id": ""
    },
    "data_source": "CFW",
    "dataclass_id": "a5883c13-39b6-34e4-ae4f-a5256bf7e27d",
    "description": "UpdateClassifier",
    "id": "33dbe0e6-f242-47a6-8ddc-eaea8f405258",
    "name": "UpdateClassifier",
    "project_id": "15645222e8744afa985c93dab6341da6",
    "workspace_id": "5e6377d9-548d-43d7-9241-fb63a75a464e"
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
