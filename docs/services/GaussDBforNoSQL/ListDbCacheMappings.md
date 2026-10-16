# ListDbCacheMappings

根据指定条件查询内存加速映射关系列表和详情。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dbcache/mappings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    string    query    映射ID，可以调用“查询内存加速映射列表和详情”接口获取。
  --limit
    optional    integer    query    查询个数上限值。取值范围：1~100。不传该参数时，默认查询前100条信息。
  --name
    optional    string    query    映射名称。名称以“*”起始，表示按照“*”后面的值模糊匹配，否则，按照实际填写的名称精确匹配查询。
  --offset
    optional    integer    query    索引位置，偏移量。
    从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询）。 取值必须为数字，不能为负数。
  --source_instance_id
    optional    string    query    源实例ID。
  --source_instance_name
    optional    string    query    源实例名称。名称以“*”起始，表示按照“*”后面的值模糊匹配，否则，按照实际填写的名称精确匹配查询。
  --target_instance_id
    optional    string    query    目标实例ID。
  --target_instance_name
    optional    string    query    目标实例名称。名称以“*”起始，表示按照“*”后面的值模糊匹配，否则，按照实际填写的名称精确匹配查询。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ListDbCacheMappings --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ListDbCacheMappings --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "source_instance_id": "value",
    "source_instance_name": "value",
    "target_instance_id": "value",
    "target_instance_name": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ListDbCacheMappings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数。
  dbcache_mappings.[N].id
    string    内存加速映射ID。
  dbcache_mappings.[N].name
    string    内存加速映射名称。
  dbcache_mappings.[N].source_instance_id
    string    源实例ID。
  dbcache_mappings.[N].source_instance_name
    string    源实例名称。
  dbcache_mappings.[N].target_instance_id
    string    目标实例ID。
  dbcache_mappings.[N].target_instance_name
    string    目标实例名称。
  dbcache_mappings.[N].status
    string    内存加速映射关系。
     - normal： 表示内存加速映射正常。
     - creating： 表示内存加速映射创建中。
     - createfail： 表示内存加速映射创建失败。
     - deleting： 表示内存加速映射解除中。
     - stopped： 表示内存加速映射停止。
     - deleted： 表示内存加速映射已解除。
  dbcache_mappings.[N].created
    string    内存加速映射创建时间。
  dbcache_mappings.[N].updated
    string    内存加速映射最新变更的时间。
  dbcache_mappings.[N].rule_count
    integer    该内存加速映射下的规则数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dbcache_mappings": [
    {
      "created": "2024-01-17T07:05:52",
      "id": "0231e002-d278-4df8-815c-8284164168e5",
      "name": "dbcache_rule_01",
      "rule_count": 10,
      "source_instance_id": "d8e6ca5a624745bcb546a227aa3ae1cfin01",
      "source_instance_name": "source_name",
      "status": "normal",
      "target_instance_id": "9136fd2a9fcd405ea4674276ce36dae8in12",
      "target_instance_name": "target_name",
      "updated": "2024-01-20T08:07:02"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
