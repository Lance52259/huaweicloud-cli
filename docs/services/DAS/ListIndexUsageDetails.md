# ListIndexUsageDetails

获取索引使用详情列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/index-usage/get-index-usage-detail-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --conditions.[N].field
    optional    string    body    过滤字段
  --conditions.[N].max_value
    optional    number    body    最大值
  --conditions.[N].min_value
    optional    number    body    最小值
  --cur_page
    optional    integer    body    当前页
  --object_name
    optional    string    body    表名称
  --per_page
    optional    integer    body    页大小
  --sort_asc
    optional    boolean    body    排序是否升序
  --sort_field
    optional    string    body    排序字段
```

## 请求示例

1. 执行 `hcloud DAS ListIndexUsageDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListIndexUsageDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "conditions": [
      {
        "field": "value",
        "max_value": 1,
        "min_value": 1
      }
    ],
    "cur_page": 1,
    "object_name": "value",
    "per_page": 1,
    "sort_asc": true,
    "sort_field": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ListIndexUsageDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  detail_list.[N].table_name
    string    表名称
  detail_list.[N].index_name
    string    索引名称
  detail_list.[N].ix_type_desc
    string    索引类型描述
  detail_list.[N].fragmentation_percentage
    number    碎片率
  detail_list.[N].index_size_mb
    number    索引占用的空间大小(MB)
  detail_list.[N].maintenance_operation
    string    维护操作
  detail_list.[N].page_count
    integer    索引占用的空间页数
  detail_list.[N].ix_seek_count
    integer    通过用户查询执行的搜索次数
  detail_list.[N].ix_scan_count
    integer    未使用索引的用户查询的扫描数
  detail_list.[N].ix_key_lookup_count
    integer    由用户查询执行的书签查找次数
  detail_list.[N].ix_update_count
    integer    通过用户查询执行的更新次数
  detail_list.[N].seek_percentage
    number    查找百分比
  detail_list.[N].scan_percentage
    number    扫描百分比
  detail_list.[N].key_lookup_percentage
    number    书签查找百分比
  detail_list.[N].update_percentage
    number    更新百分比
  detail_list.[N].is_primary_key
    boolean    索引是否是主键
  detail_list.[N].is_disabled
    boolean    索引是否被禁用
  detail_list.[N].column_list
    string    列
  detail_list.[N].fill_factor
    string    填充因子
  detail_list.[N].create_date
    integer    创建时间
  detail_list.[N].stats_last_updated
    integer    统计信息更新时间
  total
    integer    总数
  collect_time
    integer    采集时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
