# ListClickHouseDataBase

查询数据库列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/databases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    ClickHouse实例ID，严格匹配UUID规则。
  --database_name
    optional    string    query    数据库名。
  --limit
    optional    integer    query    查询记录数，默认10。不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量，默认0。从第一条数据偏移offset条数据后开始查询（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ListClickHouseDataBase --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListClickHouseDataBase --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ListClickHouseDataBase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  databases.[N]
    array<string>    数据库列表。
  total_count
    integer    数据库总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"databases\": [\n        \"black_0003_47852503\",\n        \"blackwhite_0017_22525694\",\n        \"blackwhite_0022_05703881\",\n        \"blackwhite_0022_74636728\",\n        \"db_par_00473111\",\n        \"db_par_06456394\",\n        \"db_par_09021212\",\n        \"db_par_12417082\",\n        \"db_par_14323386\",\n        \"db_par_19408230\"\n    ],\n    \"total_count\": 42,\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
