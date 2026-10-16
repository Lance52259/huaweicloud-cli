# ListRouteTables

查询路由表列表。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --er_id
    required    string    path    企业路由器实例ID
  --is_default_association_table
    optional    boolean    query    是否为默认关联路由表
  --is_default_propagation_table
    optional    boolean    query    是否为默认传播路由表
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：0~2000。
  --marker
    optional    string    query    上一页最后一条记录的企业路由器实例的id，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --sort_dir.[N]
    optional    array<string>    query    返回结果按照升序或降序排列，默认为asc,降序为desc
  --sort_key.[N]
    optional    array<string>    query    按关键字排序，默认按照id排序，可选值:id|name|state
  --state.[N]
    optional    array<string>    query    状态
```

## 请求示例

1. 执行 `hcloud ER ListRouteTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER ListRouteTables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "er_id": "value",
    "project_id": "value"
  },
  "query": {
    "is_default_association_table": true,
    "is_default_propagation_table": true,
    "limit": 1,
    "marker": "value",
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ],
    "state.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud ER ListRouteTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "1"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "route_tables": [
    {
      "description": "rtb-for-a",
      "id": "4ab54142-7c92-48ad-8288-77727a231052",
      "is_default_association": false,
      "is_default_propagation": false,
      "name": "my-router-table1",
      "state": "available",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ]
    },
    {
      "description": "rtb-for-b",
      "id": "4ab54142-7c92-48ad-8288-77727a231053",
      "is_default_association": false,
      "is_default_propagation": false,
      "name": "my-router-table2",
      "state": "available",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
