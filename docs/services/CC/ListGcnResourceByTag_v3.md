# ListGcnResourceByTag

通过标签过滤中心网络资源。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/gcn/resource-instances/filter`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    string    query    每页返回的个数。
    取值范围：1~2000。
  --offset
    optional    string    query    （索引位置，偏移量）， 从offset指定的下一条数据开始查询。 查询第一页数据时，不需要传入此参数，查询后续页码数据时，将查询前一页数据时响应体中的值带入此参数（action为count时无此参数） 从第一条数据偏移offset条数据后开始查询，如果action为filter默认为0（偏移0条数据，表示从第一条数据开始查询）,必须为数字，不能为负数。
  --matches.[N].key
    optional    string    body    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --matches.[N].value
    optional    string    body    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  --sys_tags.[N].key
    optional    string    body    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --sys_tags.[N].values.[N]
    optional    array<string>    body    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  --tags.[N].key
    optional    string    body    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --tags.[N].values.[N]
    optional    array<string>    body    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，该字段为true时查询所有不带标签的资源，此时忽略 “tags”字段。
```

## 请求示例

1. 执行 `hcloud CC ListGcnResourceByTag/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListGcnResourceByTag/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "sys_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud CC ListGcnResourceByTag/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": {
        "central_network": {
          "created_at": "2023-10-09T06:22:40.856Z",
          "domain_id": "XXX",
          "enterprise_project_id": "0",
          "id": "e096c86f-817c-418c-945c-6b1d8860a15d",
          "name": "name",
          "state": "CREATING",
          "updated_at": "2023-10-09T06:22:40.856Z"
        }
      },
      "resource_id": "e096c86f-817c-418c-945c-6b1d8860a15d",
      "resource_name": "name",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
