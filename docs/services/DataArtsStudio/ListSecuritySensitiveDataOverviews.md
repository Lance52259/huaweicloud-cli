# ListSecuritySensitiveDataOverviews

查询敏感数据发现概览结果(以分类和密级为单位)

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/sensitive-data/result/overview`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --cluster_name
    optional    string    query    集群名称
  --database_name
    optional    string    query    数据库名称
  --datasource
    optional    string    query    数据源类型,HIVE数据源,DWS数据源,DLI数据源
  --schema_name
    optional    string    query    schema名称
  --table_name
    optional    string    query    表名称
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListSecuritySensitiveDataOverviews --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecuritySensitiveDataOverviews --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "database_name": "value",
    "datasource": "value",
    "schema_name": "value",
    "table_name": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSecuritySensitiveDataOverviews --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  secrecy_level_statistics.[N].secrecy_level_id
    string    密级ID
  secrecy_level_statistics.[N].secrecy_level_name
    string    密级名称
  secrecy_level_statistics.[N].secrecy_level_number
    integer    密级的等级
  secrecy_level_statistics.[N].count
    integer    当前密级下的敏感字段数量
  category_statistics.[N].root_id
    string    当前分类节点的根节点id,根节点的
  category_statistics.[N].parent_id
    string    当前分类节点的父节点id
  category_statistics.[N].category_id
    string    分类的Id
  category_statistics.[N].category_name
    string    分类的名称
  category_statistics.[N].category_path
    string    分类path
  category_statistics.[N].count
    integer    当前分类下的敏感字段数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category_statistics": [
    {
      "category_id": "07500201b1734a459896b80a8fd7fa59",
      "category_name": "test1",
      "category_path": "test1",
      "children": [
        {
          "category_id": "028c98f833d14109906a4a2a27a87547",
          "category_name": "test5",
          "category_path": "test1/test5",
          "children": [],
          "count": 0,
          "parent_id": "07500201b1734a459896b80a8fd7fa59",
          "root_id": "07500201b1734a459896b80a8fd7fa59"
        },
        {
          "category_id": "13e9eeb0d0ed4de88c1df3262f9b333c",
          "category_name": "test3",
          "category_path": "test1/test3",
          "children": [],
          "count": 0,
          "parent_id": "07500201b1734a459896b80a8fd7fa59",
          "root_id": "07500201b1734a459896b80a8fd7fa59"
        },
        {
          "category_id": "4603eaff332544e4858fa7f328ecea2a",
          "category_name": "test6",
          "category_path": "test1/test6",
          "children": [],
          "count": 0,
          "parent_id": "07500201b1734a459896b80a8fd7fa59",
          "root_id": "07500201b1734a459896b80a8fd7fa59"
        },
        {
          "category_id": "5b46ec0ffc9249b59b9bcb4db2a276bf",
          "category_name": "test2",
          "category_path": "test1/test2",
          "children": [],
          "count": 0,
          "parent_id": "07500201b1734a459896b80a8fd7fa59",
          "root_id": "07500201b1734a459896b80a8fd7fa59"
        },
        {
          "category_id": "b82cb60a51ef47d8a1585cc1f1a75612",
          "category_name": "test4",
          "category_path": "test1/test4",
          "children": [],
          "count": 0,
          "parent_id": "07500201b1734a459896b80a8fd7fa59",
          "root_id": "07500201b1734a459896b80a8fd7fa59"
        }
      ],
      "count": 4,
      "parent_id": "-1",
      "root_id": "07500201b1734a459896b80a8fd7fa59"
    }
  ],
  "secrecy_level_statistics": [
    {
      "count": 6,
      "secrecy_level_id": "8a948048831b060101831b2ee3be0000",
      "secrecy_level_name": "testSecrecyLevel01",
      "secrecy_level_number": 2
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
