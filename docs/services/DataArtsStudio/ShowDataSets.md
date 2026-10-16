# ShowDataSets

资产搜索

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/datamap/entities/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance
    required    string    header    实例id
  --limit
    required    integer    body    分页显示每页返回结果数。默认值100
  --offset
    required    integer    body    偏移量，默认值0
  --facets.[N]
    optional    array<string>    body    条件参数列表
  --filter.attribute
    optional    string    body    过滤属性维度，枚举值：typeName、base.DataAsset.sourceType、classifications.name、tags.name、securityLevel.name、workspaceId
  --filter.condition
    optional    string    body    条件拼接准则，取值范围 AND,OR
  --filter.operator
    optional    string    body    操作表示，枚举值：EQ、IN
  --filter.value.[N]
    optional    array<string>    body    属性过滤值，根据attribute变化。如attribute为数据源：base.DataAsset.sourceType，则值可为["dws", "hive"]
  --owner
    optional    string    body    所有者
  --query
    optional    string    body    查询关键字
  --query_privilege
    optional    boolean    body    是否校验权限，默认值false
  --relationship_attributes.[N]
    optional    array<string>    body    关联关系属性
  --sort.[N].attribute
    optional    string    body    属性
  --sort.[N].order
    optional    string    body    排序枚举值，取值范围DESC、ASC， 默认值ASC
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowDataSets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowDataSets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "facets": [
      {}
    ],
    "filter": {
      "attribute": "value",
      "condition": "value",
      "operator": "value",
      "value": [
        {}
      ]
    },
    "limit": 1,
    "offset": 1,
    "owner": "value",
    "query": "value",
    "query_privilege": true,
    "relationship_attributes": [
      {}
    ],
    "sort": [
      {
        "attribute": "value",
        "order": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowDataSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    number    查询结果总量
  entities.[N].version
    number    数据版本
  entities.[N].relationship_attributes
    object    关联关系属性，数据类型Map<String, Object>
  entities.[N].super_type_names.[N]
    array<string>    父类资产类型
  entities.[N].business_attributes
    object    业务属性，数据类型Map<String, Map<String, Object>>
  entities.[N].multi_attributes
    object    承担密级和标签的多值对象数据结构，数据结构Map<String, List<Map<String, Object>>>
  entities.[N].privilege_info.privileges.[N]
    array<string>    特权列表
  entities.[N].privilege_info.inherit_privileges.[N]
    array<string>    继承特权列表
  entities.[N].extended_attributes
    object    拓展属性，数据结构Map<String, Object>
  entities.[N].guid
    string    资产guid
  entities.[N].type_name
    string    资产类型名称
  entities.[N].type_display_name
    string    类型展示名称
  entities.[N].display_text
    string    展示名称
  entities.[N].attributes
    object    资产属性，Map<String, Object>
  entities.[N].updated_attributes.[N]
    array<string>    修改属性列表
  entities.[N].project_id
    string    项目id
  entities.[N].domain_id
    string    主账号id
  entities.[N].instance_id.[N]
    array<string>    实例化id
  entities.[N].workspace_id.[N]
    array<string>    空间id列表
  entities.[N].status
    string    状态
  entities.[N].created_by
    string    创建人
  entities.[N].updated_by
    string    修改人
  entities.[N].create_time
    string    创建时间
  entities.[N].update_time
    string    修改时间
  facets.[N]
    array<object>    资产分类facets维度信息列表，数据结构List<Map<String, List<Aggregation>>> 取值为count
  metrics
    object    资产分类metrics维度信息列表，数据结构List<Map<String, List<Aggregation>>>  取值为aggregation
  referred_entities
    object    关联资产，数据类型Map<String, Entity>
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cout": 1234,
  "entities": [
    {
      "attributes": {
        "baseType": "Source",
        "catalogId": "",
        "click_through": 10,
        "clusterId": "",
        "createTime": "2022-12-09T01:59:42.319+00:00",
        "description": "This temp entity was generated from DLF lineage service",
        "favorites_count": 0,
        "host": "",
        "id": "f9338475eb8c4cbda61b85c05908a432",
        "is_favorite": 0,
        "name": "dws_4autotest1_nomodify",
        "owner": "username",
        "path": "",
        "port": 8000,
        "projectId": "",
        "qualifiedName": "dws@a96be22c-77f3-46ea-96ab-c8913052ec7d",
        "sourceType": "dws",
        "workspaceVsId": {}
      },
      "business_attributes": {
        "businessName": {
          "confidence": 1,
          "confirmed": true,
          "name": "dws0505"
        }
      },
      "click_through": 10,
      "create_time": "2023-05-17T06:32:00.511+00:00",
      "display_text": "dws0505",
      "domain_id": 123456,
      "extended_attributes": {},
      "favorite_count": 0,
      "guid": "a14d047e-3d67-4f71-90f0-53b6759a7fa5",
      "instance_id": [
        "123456"
      ],
      "multi_attributes": {
        "tags": [
          {
            "confidence": 1,
            "confirmed": false,
            "name": "个人数据误删"
          }
        ]
      },
      "privilege_info": {
        "inherit_privileges": [],
        "privileges": []
      },
      "project_id": 123456,
      "status": "ACTIVE",
      "super_type_names": [
        "base.Asset",
        "base.Infrastructure"
      ],
      "type_display_name": "数据源",
      "type_name": "dataasset.Source",
      "update_time": "2023-05-17T06:32:00.511+00:00",
      "updated_by": "username",
      "version": 0,
      "workspace_id": [
        "123456"
      ]
    }
  ],
  "facets": [
    {
      "typeName": [
        {
          "aggregation": 0,
          "children": [],
          "count": 816,
          "id": "dataasset.Table",
          "value": "dataasset.Table"
        },
        {
          "aggregation": 0,
          "children": [],
          "count": 103,
          "id": "dlm.API",
          "value": "dlm.API"
        }
      ]
    },
    {
      "base.DataAsset.sourceType": [
        {
          "aggregation": 0,
          "children": [],
          "count": 1,
          "id": "dli",
          "value": "dli"
        },
        {
          "aggregation": 0,
          "children": [],
          "count": 1,
          "id": "hive",
          "value": "hive"
        }
      ]
    },
    {
      "classifications.name": [
        {
          "aggregation": 0,
          "children": [],
          "count": 2,
          "id": "01d1d582b14c4dfe8ebe53b15d88ffc2/c1549ae148144a37b219344892a5568f",
          "value": "01d1d582b14c4dfe8ebe53b15d88ffc2/c1549ae148144a37b219344892a5568f"
        },
        {
          "aggregation": 0,
          "children": [],
          "count": 2,
          "id": "01d1d582b14c4dfe8ebe53b15d88ffc2/e1893cd5baf34182b9d2e2728a02a2a8",
          "value": "01d1d582b14c4dfe8ebe53b15d88ffc2/e1893cd5baf34182b9d2e2728a02a2a8"
        }
      ]
    },
    {
      "tags.name": [
        {
          "aggregation": 0,
          "children": [],
          "count": 2,
          "id": "tag_testmLEi",
          "value": "tag_testmLEi"
        },
        {
          "aggregation": 0,
          "children": [],
          "count": 2,
          "id": "个人数据误删",
          "value": "个人数据误删"
        }
      ]
    },
    {
      "securityLevel.name": [
        {
          "aggregation": 0,
          "children": [],
          "count": 2,
          "id": "8a9480037c747038017c77363e510000",
          "value": "8a9480037c747038017c77363e510000"
        }
      ]
    },
    {
      "workspaceId": [
        {
          "aggregation": 0,
          "children": [],
          "count": 1234,
          "id": "1b59d3c777ad4d619b89eeac4f3cce87",
          "value": "1b59d3c777ad4d619b89eeac4f3cce87"
        }
      ]
    },
    {
      "category.path": [
        {
          "aggregation": 0,
          "children": [],
          "count": 1234,
          "id": "eeb055e69c624311b6b9cfee89a4ec70/ceshi_test",
          "value": "ceshi_test"
        },
        {
          "aggregation": 0,
          "children": [
            {
              "aggregation": 0,
              "children": [
                {
                  "aggregation": 0,
                  "children": [],
                  "count": 1234,
                  "id": "1b59d3c777ad4d619b89eeac4f3cce87/交通/行程记录/行程事实",
                  "value": "行程事实"
                }
              ],
              "count": 1234,
              "id": "1b59d3c777ad4d619b89eeac4f3cce87/交通/行程记录",
              "value": "行程记录"
            }
          ],
          "count": 1234,
          "id": "1b59d3c777ad4d619b89eeac4f3cce87/交通",
          "value": "交通"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
