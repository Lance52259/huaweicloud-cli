# CreateAndUpdatePermission

配置数据集权限

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/datasets/{{dataset_id}}/permissions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --dataset_id
    required    string    path    dataset_id
  --dataset_id
    required    string    body    数据集ID
  --is_open
    required    integer    body    当前规则是否生效
  --name
    required    string    body    规则名称
  --permission_type
    required    string    body    权限类型：
    COLUMN、ROW
  --rule_scope
    required    string    body    规则范围：ALL：全部用户生效；SPECIFIED：指定用户生效；SPECIFIED_NOT：指定用户不生效。
    权限类型为行权限时允许值：ALL、SPECIFIED
    权限类型为列权限时允许值：ALL、SPECIFIED、SPECIFIED_NOT
  --rule_type
    required    string    body    规则类型：
    权限类型为COLUMN时：MASK：数据脱敏；FORBID：禁止查看；
    权限类型为ROW时：
    BY_CONDITION：条件组合授权
    BY_TAG：用户标签授权
  --display_fields.field_map.{*}
    optional    string    body    字段描述
  --display_fields.group_map.{*}
    optional    string    body    用户组描述
  --display_fields.user_map.{*}
    optional    string    body    用户描述
  --id
    optional    string    body    规则ID
  --rule_content.column_ids.[N]
    optional    array<string>    body    字段id列表
  --rule_content.condition_node
    optional    object    body    条件信息
  --rule_content.first
    optional    integer    body    自定义情况下待处理字符的开始位置
  --rule_content.last
    optional    integer    body    自定义情况下待处理字符的结束位置
  --rule_content.logic_operator
    optional    string    body    当前层次下sub_conditions条件间关联关系；AND|OR
  --rule_content.mask_type
    optional    string    body    脱敏类型：PRESET_STYLE_1,PRESET_STYLE_2,PRESET_STYLE_3,RETAIN_FIRST_N_LAST_M,RETAIN_N_TO_M,REPLACE_SPECIAL_CHARACTERS,RETAIN_SPECIAL_CHARACTERS,BEFORE_SPECIAL_CHARACTERS,AFTER_SPECIAL_CHARACTERS
  --rule_content.special_words.[N]
    optional    array<string>    body    特殊字符列表
  --rule_content.sub_conditions.[N].condition_node.column_id
    optional    string    body    字段ID
  --rule_content.sub_conditions.[N].condition_node.column_name
    optional    string    body    字段名称
  --rule_content.sub_conditions.[N].condition_node.data_type
    optional    string    body    字段类型
  --rule_content.sub_conditions.[N].condition_node.execute_expression
    optional    string    body    可执行函数表达式
  --rule_content.sub_conditions.[N].condition_node.is_measure
    optional    boolean    body    是否为度量字段
  --rule_content.sub_conditions.[N].condition_node.relation_operator
    optional    string    body    条件符；注：一下括号中的内容为枚举的解释，非条件符组成部分。 EQUAL-TO（=）、 NOT-EQUAL（!=）、 GREATER-THAN（>）、 GREATER-THAN-OR-EQUAL-TO（>=）、 LESS-THAN（<）、 LESS-THAN-OR-EQUAL-TO（<=）、 ””（无条件符）、 BETWEEN、 ABSOLUTE（absolute）、 IN、NOT-IN、 START-WITH、 NOT-START-WITH、 END-WITH、 NOT-END-WITH、 CONTAIN、 NOT-CONTAIN、 NULL（IS NULL）、 NOT-NULL（IS NOT NULL）
  --rule_content.sub_conditions.[N].condition_node.value.value_names
    optional    string    body    值名称列表；当value_type为TAG_USER_GROUP、TAG_USER时必须存在
  --rule_content.sub_conditions.[N].condition_node.value.value_type
    optional    string    body    值类型；ENUM、CONDITION、TAG_USER_GROUP、TAG_USER
  --rule_content.sub_conditions.[N].condition_node.value.values.[N]
    optional    array<string>    body    值列表
  --rule_content.sub_conditions.[N].logic_operator
    optional    string    body    当前层sub_conditions条件间关联关系；AND|OR
  --rule_user.user_groups.[N]
    optional    array<string>    body    用户组id列表
  --rule_user.users.[N]
    optional    array<string>    body    用户列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsInsight CreateAndUpdatePermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight CreateAndUpdatePermission --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dataset_id": "5994345e-1ae0-4b4a-a476-48ea10b4bbd3",
    "display_fields": {
      "field_map": {
        "{*}": "value"
      },
      "group_map": {
        "{*}": "value"
      },
      "user_map": {
        "{*}": "value"
      }
    },
    "id": "string",
    "is_open": 1,
    "name": "行权限8",
    "permission_type": "ROW",
    "rule_content": {
      "column_ids": [
        {}
      ],
      "condition_node": {},
      "first": 1,
      "last": 1,
      "logic_operator": "string",
      "mask_type": "RETAIN_FIRST_N_LAST_M",
      "special_words": [
        {}
      ],
      "sub_conditions": [
        {
          "condition_node": {
            "column_id": "cf610dc3-a43e-4c09-aec5-a7aeedb19822.ca_country",
            "column_name": "ca_country",
            "data_type": "value",
            "execute_expression": "value",
            "is_measure": false,
            "relation_operator": "CONTAIN",
            "value": {
              "value_names": "value",
              "value_type": "CONDITION",
              "values": [
                {}
              ]
            }
          },
          "logic_operator": "AND"
        }
      ]
    },
    "rule_scope": "ALL",
    "rule_type": "BY_CONDITION",
    "rule_user": {
      "user_groups": [
        {}
      ],
      "users": [
        {}
      ]
    }
  },
  "path": {
    "dataset_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsInsight CreateAndUpdatePermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    规则ID
  name
    string    规则名称
  dataset_id
    string    数据集ID
  is_open
    integer    当前规则是否生效
  permission_type
    string    权限类型：
    COLUMN、ROW
  rule_scope
    string    规则范围：ALL：全部用户生效；SPECIFIED：指定用户生效；SPECIFIED_NOT：指定用户不生效。
    权限类型为行权限时允许值：ALL、SPECIFIED
    权限类型为列权限时允许值：ALL、SPECIFIED、SPECIFIED_NOT
  rule_type
    string    规则类型：
    权限类型为COLUMN时：MASK：数据脱敏；FORBID：禁止查看；
    权限类型为ROW时：
    BY_CONDITION：条件组合授权
    BY_TAG：用户标签授权
  rule_user.user_groups.[N]
    array<string>    用户组id列表
  rule_user.users.[N]
    array<string>    用户列表
  rule_content.last
    integer    自定义情况下待处理字符的结束位置
  rule_content.first
    integer    自定义情况下待处理字符的开始位置
  rule_content.mask_type
    string    脱敏类型：PRESET_STYLE_1,PRESET_STYLE_2,PRESET_STYLE_3,RETAIN_FIRST_N_LAST_M,RETAIN_N_TO_M,REPLACE_SPECIAL_CHARACTERS,RETAIN_SPECIAL_CHARACTERS,BEFORE_SPECIAL_CHARACTERS,AFTER_SPECIAL_CHARACTERS
  rule_content.column_ids.[N]
    array<string>    字段id列表
  rule_content.special_words.[N]
    array<string>    特殊字符列表
  rule_content.logic_operator
    string    当前层次下sub_conditions条件间关联关系；AND|OR
  rule_content.condition_node
    object    条件信息
  rule_content.sub_conditions.[N].logic_operator
    string    当前层sub_conditions条件间关联关系；AND|OR
  rule_content.sub_conditions.[N].condition_node.column_id
    string    字段ID
  rule_content.sub_conditions.[N].condition_node.column_name
    string    字段名称
  rule_content.sub_conditions.[N].condition_node.is_measure
    boolean    是否为度量字段
  rule_content.sub_conditions.[N].condition_node.execute_expression
    string    可执行函数表达式
  rule_content.sub_conditions.[N].condition_node.relation_operator
    string    条件符；注：一下括号中的内容为枚举的解释，非条件符组成部分。 EQUAL-TO（=）、 NOT-EQUAL（!=）、 GREATER-THAN（>）、 GREATER-THAN-OR-EQUAL-TO（>=）、 LESS-THAN（<）、 LESS-THAN-OR-EQUAL-TO（<=）、 ””（无条件符）、 BETWEEN、 ABSOLUTE（absolute）、 IN、NOT-IN、 START-WITH、 NOT-START-WITH、 END-WITH、 NOT-END-WITH、 CONTAIN、 NOT-CONTAIN、 NULL（IS NULL）、 NOT-NULL（IS NOT NULL）
  rule_content.sub_conditions.[N].condition_node.data_type
    string    字段类型
  rule_content.sub_conditions.[N].condition_node.value.values.[N]
    array<string>    值列表
  rule_content.sub_conditions.[N].condition_node.value.value_type
    string    值类型；ENUM、CONDITION、TAG_USER_GROUP、TAG_USER
  rule_content.sub_conditions.[N].condition_node.value.value_names
    string    值名称列表；当value_type为TAG_USER_GROUP、TAG_USER时必须存在
  display_fields.field_map.{*}
    string    字段描述
  display_fields.group_map.{*}
    string    用户组描述
  display_fields.user_map.{*}
    string    用户描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dataset_id": "5994345e-1ae0-4b4a-a476-48ea10b4bbd3",
  "display_fields": {
    "field_map": null,
    "group_map": {},
    "user_map": {}
  },
  "id": "64b76272-daed-49bd-a7e2-46cd7dab427e",
  "is_open": true,
  "name": "行权限8",
  "permission_type": "ROW",
  "rule_content": {
    "condition_node": null,
    "logic_operator": "AND",
    "sub_conditions": [
      {
        "condition_node": {
          "column_id": "cf610dc3-a43e-4c09-aec5-a7aeedb19822.ca_country",
          "column_name": "ca_country",
          "data_type": null,
          "execute_expression": null,
          "is_measure": false,
          "relation_operator": "CONTAIN",
          "value": {
            "value_names": null,
            "value_type": "CONDITION",
            "values": [
              "123"
            ]
          }
        },
        "logic_operator": null,
        "sub_conditions": []
      },
      {
        "condition_node": {
          "column_id": "cf610dc3-a43e-4c09-aec5-a7aeedb19822.ca_zip",
          "column_name": "ca_zip",
          "data_type": null,
          "execute_expression": null,
          "is_measure": false,
          "relation_operator": "CONTAIN",
          "value": {
            "value_names": null,
            "value_type": "CONDITION",
            "values": [
              "weq"
            ]
          }
        },
        "logic_operator": null,
        "sub_conditions": []
      },
      {
        "condition_node": null,
        "logic_operator": "OR",
        "sub_conditions": [
          {
            "condition_node": {
              "column_id": "2d83ad17-32bb-4002-9c55-2a47415bdaf6.cs_item_sk",
              "column_name": "cs_item_sk",
              "data_type": null,
              "execute_expression": null,
              "is_measure": true,
              "relation_operator": "NOT-EQUAL",
              "value": {
                "value_names": null,
                "value_type": "CONDITION",
                "values": [
                  "12"
                ]
              }
            },
            "logic_operator": null,
            "sub_conditions": []
          }
        ]
      }
    ]
  },
  "rule_scope": "ALL",
  "rule_type": "BY_CONDITION",
  "rule_user": {
    "user_groups": null,
    "users": []
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
