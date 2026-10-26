# ListTemplateDatabaseComparisons

查询模板数据库对比列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/fullsql/query-tpl-db-cmp-list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_at1
    required    integer    query    比较时间段1的结束时间，Unix timestamp，单位：毫秒
  --instance_id
    required    string    query    实例ID，实例的唯一标识
  --start_at1
    required    integer    query    比较时间段1的开始时间，Unix timestamp，单位：毫秒
  --asc
    optional    boolean    query    排序顺序，true（正序）、false（逆序）
  --db_name_list
    optional    array<string>    query    数据库列表
  --end_at2
    optional    integer    query    比较时间段2的结束时间，Unix timestamp，单位：毫秒
  --keyword
    optional    string    query    关键字
  --node_id
    optional    string    query    节点ID，实例节点的唯一标识
  --operation
    optional    string    query    操作类型，可组合，用逗号分隔
  --size
    optional    integer    query    数量，默认30
  --sort
    optional    string    query    排序字段，取值范围：executeNum（执行次数）、totalCost（总耗时）、avgCost（平均耗时）、totalScan（总扫描行数）、avgScan（平均扫描行数）
  --start_at2
    optional    integer    query    比较时间段2的开始时间，Unix timestamp，单位：毫秒
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ListTemplateDatabaseComparisons --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListTemplateDatabaseComparisons --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asc": true,
    "db_name_list": [
      "value1"
    ],
    "end_at1": 1,
    "end_at2": 1,
    "instance_id": "value",
    "keyword": "value",
    "node_id": "value",
    "operation": "value",
    "size": 1,
    "sort": "value",
    "start_at1": 1,
    "start_at2": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ListTemplateDatabaseComparisons --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  db_name_list.[N]
    array<string>    数据库列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
