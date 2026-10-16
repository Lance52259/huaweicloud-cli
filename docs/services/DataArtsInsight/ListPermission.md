# ListPermission

获取数据集权限列表

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/datasets/{{dataset_id}}/permissions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --dataset_id
    required    string    path    dataset_id
  --permission_type
    required    string    query    权限类别：ROW或COLUMN
  --limit
    optional    integer    query    返回列表数量
  --offset
    optional    integer    query    偏移值
  --sort_dir
    optional    string    query    排序类别：desc、asc
  --sort_key
    optional    string    query    排序字段 isOpen
```

## 请求示例

1. 执行 `hcloud DataArtsInsight ListPermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight ListPermission --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "dataset_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "permission_type": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud DataArtsInsight ListPermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数据总量
  page_data.[N].id
    string    规则ID
  page_data.[N].name
    string    规则名称
  page_data.[N].dataset_id
    string    数据集ID
  page_data.[N].is_open
    integer    当前规则是否生效
  page_data.[N].permission_type
    string    权限类型：
    COLUMN、ROW
  page_data.[N].rule_scope
    string    规则范围：ALL：全部用户生效；SPECIFIED：指定用户生效；SPECIFIED_NOT：指定用户不生效。
    权限类型为行权限时允许值：ALL、SPECIFIED
    权限类型为列权限时允许值：ALL、SPECIFIED、SPECIFIED_NOT
  page_data.[N].rule_type
    string    规则类型：
    权限类型为COLUMN时：MASK：数据脱敏；FORBID：禁止查看；
    权限类型为ROW时：
    BY_CONDITION：条件组合授权
    BY_TAG：用户标签授权
  page_data.[N].rule_user.user_groups.[N]
    array<string>    用户组id列表
  page_data.[N].rule_user.users.[N]
    array<string>    用户列表
  page_data.[N].rule_content.last
    integer    自定义情况下待处理字符的结束位置
  page_data.[N].rule_content.first
    integer    自定义情况下待处理字符的开始位置
  page_data.[N].rule_content.mask_type
    string    脱敏类型：PRESET_STYLE_1,PRESET_STYLE_2,PRESET_STYLE_3,RETAIN_FIRST_N_LAST_M,RETAIN_N_TO_M,REPLACE_SPECIAL_CHARACTERS,RETAIN_SPECIAL_CHARACTERS,BEFORE_SPECIAL_CHARACTERS,AFTER_SPECIAL_CHARACTERS
  page_data.[N].rule_content.column_ids.[N]
    array<string>    字段id列表
  page_data.[N].rule_content.special_words.[N]
    array<string>    特殊字符列表
  page_data.[N].rule_content.logic_operator
    string    当前层次下sub_conditions条件间关联关系；AND|OR
  page_data.[N].rule_content.condition_node
    object    条件信息
  page_data.[N].rule_content.sub_conditions.[N].logic_operator
    string    当前层sub_conditions条件间关联关系；AND|OR
  page_data.[N].rule_content.sub_conditions.[N].condition_node.column_id
    string    字段ID
  page_data.[N].rule_content.sub_conditions.[N].condition_node.column_name
    string    字段名称
  page_data.[N].rule_content.sub_conditions.[N].condition_node.is_measure
    boolean    是否为度量字段
  page_data.[N].rule_content.sub_conditions.[N].condition_node.execute_expression
    string    可执行函数表达式
  page_data.[N].rule_content.sub_conditions.[N].condition_node.relation_operator
    string    条件符；注：一下括号中的内容为枚举的解释，非条件符组成部分。 EQUAL-TO（=）、 NOT-EQUAL（!=）、 GREATER-THAN（>）、 GREATER-THAN-OR-EQUAL-TO（>=）、 LESS-THAN（<）、 LESS-THAN-OR-EQUAL-TO（<=）、 ””（无条件符）、 BETWEEN、 ABSOLUTE（absolute）、 IN、NOT-IN、 START-WITH、 NOT-START-WITH、 END-WITH、 NOT-END-WITH、 CONTAIN、 NOT-CONTAIN、 NULL（IS NULL）、 NOT-NULL（IS NOT NULL）
  page_data.[N].rule_content.sub_conditions.[N].condition_node.data_type
    string    字段类型
  page_data.[N].rule_content.sub_conditions.[N].condition_node.value.values.[N]
    array<string>    值列表
  page_data.[N].rule_content.sub_conditions.[N].condition_node.value.value_type
    string    值类型；ENUM、CONDITION、TAG_USER_GROUP、TAG_USER
  page_data.[N].rule_content.sub_conditions.[N].condition_node.value.value_names
    string    值名称列表；当value_type为TAG_USER_GROUP、TAG_USER时必须存在
  page_data.[N].display_fields.field_map.{*}
    string    字段描述
  page_data.[N].display_fields.group_map.{*}
    string    用户组描述
  page_data.[N].display_fields.user_map.{*}
    string    用户描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 3,
  "page_data": [
    {
      "dataset_id": "1e27d682-e129-4589-ad8e-673f02d395f4",
      "display_fields": {
        "field_map": {
          "fd7ce9d6-6dae-4126-bd51-36fc0ee3ce54.amount": "amount"
        },
        "group_map": {},
        "user_map": {}
      },
      "id": "57b2fdff-3c1b-43cb-8f52-e15e35a361ea",
      "is_open": true,
      "name": "COLUMN",
      "permission_type": "COLUMN",
      "project_id": "06086703a500d4982fb3c00f9feee911",
      "rule_content": {
        "column_ids": [
          "fd7ce9d6-6dae-4126-bd51-36fc0ee3ce54.amount"
        ],
        "first": 1,
        "last": 1,
        "mask_type": "RETAIN_FIRST_N_LAST_M",
        "special_words": [
          "xxx"
        ]
      },
      "rule_scope": "ALL",
      "rule_type": "MASK",
      "rule_user": {
        "user_groups": [],
        "users": []
      },
      "workspace_Id": "06086703a500d4982fb3c00f9feee911"
    },
    {
      "dataset_id": "83174d13-c2a3-426f-b657-829addaba20e",
      "display_fields": null,
      "id": "3ee7da33-dace-40a8-8ddf-c6dfa485fbf1",
      "is_open": true,
      "name": "USER_TAG",
      "permission_type": "ROW",
      "rule_content": {
        "condition_node": null,
        "logic_operator": "AND",
        "sub_conditions": [
          {
            "condition_node": {
              "column_id": "ae756722-b74c-4752-9630-43ca65d0d12c.buyer_name",
              "column_name": "buyer_name",
              "is_measure": false,
              "relation_operator": "",
              "value": {
                "value_names": [
                  "userGroup2"
                ],
                "value_type": "TAG_USER_GROUP",
                "values": [
                  "0b1a3355-4ffa-4340-9b5d-0bd85668cbd4"
                ]
              }
            },
            "logic_operator": null
          },
          {
            "condition_node": {
              "column_id": "ae756722-b74c-4752-9630-43ca65d0d12c.buyer_name",
              "column_name": "buyer_name",
              "is_measure": false,
              "relation_operator": "",
              "value": {
                "value_names": [
                  "userGroup2"
                ],
                "value_type": "TAG_USER_GROUP",
                "values": [
                  "0b1a3355-4ffa-4340-9b5d-0bd85668cbd4"
                ]
              }
            },
            "logic_operator": null
          }
        ]
      },
      "rule_scope": "ALL",
      "rule_type": "BY_TAG",
      "rule_user": {
        "user_groups": [],
        "users": []
      }
    },
    {
      "dataset_id": "83174d13-c2a3-426f-b657-829addaba20e",
      "display_fields": {
        "field_map": null,
        "group_map": {},
        "user_map": {
          "60716987b3dc4d9fb68b8dff1e733bb4": "auth_test",
          "774d5ac55eeb4950aabc86513080f9ba": "chenxiantao",
          "d6e7d57ed1b94534a6c943de304ae564": "abac_test"
        }
      },
      "id": "85f14b04-ef3d-4ebc-a9ee-c651f563d67c",
      "is_open": true,
      "name": "测试",
      "permission_type": "ROW",
      "rule_content": {
        "condition_node": null,
        "logic_operator": "AND",
        "sub_conditions": [
          {
            "condition_node": {
              "column_id": "ae756722-b74c-4752-9630-43ca65d0d12c.buyer_name",
              "column_name": "buyer_name",
              "is_measure": false,
              "relation_operator": "CONTAIN",
              "value": {
                "value_type": "CONDITION",
                "values": [
                  "123"
                ]
              }
            },
            "logic_operator": null
          },
          {
            "condition_node": null,
            "logic_operator": "OR",
            "sub_conditions": [
              {
                "condition_node": {
                  "column_id": "ae756722-b74c-4752-9630-43ca65d0d12c.buyer_name",
                  "column_name": "buyer_name",
                  "is_measure": false,
                  "relation_operator": "CONTAIN",
                  "value": {
                    "value_type": "CONDITION",
                    "values": [
                      "qwe"
                    ]
                  }
                },
                "logic_operator": null
              }
            ]
          }
        ]
      },
      "rule_scope": "SPECIFIED",
      "rule_type": "BY_CONDITION",
      "rule_user": {
        "user_groups": [],
        "users": [
          "d6e7d57ed1b94534a6c943de304ae564",
          "60716987b3dc4d9fb68b8dff1e733bb4",
          "774d5ac55eeb4950aabc86513080f9ba"
        ]
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
