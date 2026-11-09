# ListElasticResourcePoolScaleRecords

查询当前弹性资源池扩缩容历史记录

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/elastic-resource-pools/{{elastic_resource_pool_name}}/scale-records`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --elastic_resource_pool_name
    required    string    path    弹性资源池名称
  --end_time
    optional    integer    query    end_time用于查询扩缩容历史的结束时间，该时间点不能小于开始时间，不能大于当前时间。时间格式为unix时间戳，单位：毫秒。
    ①若end_time为空，则查询start_time到当前时间点的数据。
    ②查询当前时间点前15天到当前时间的数据（start_time和end_time同时为空）。
  --limit
    optional    integer    query    当前分页条数
  --offset
    optional    integer    query    偏移量
  --start_time
    optional    integer    query    start_time用于查询扩缩容历史的开始时间，该时间点需大于当前时间点减30天，必须小于end_time 。时间格式为unix时间戳，单位：毫秒。
    ①若start_time为空，则查询end_time前七天到end_time的数据（end_time最大不能大于当前时间30天）。
    ②查询当前时间点前15天到当前时间点的数据（start_time和end_time同时为空）。
  --status
    optional    string    query    弹性资源池扩缩容的状态
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ListElasticResourcePoolScaleRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListElasticResourcePoolScaleRecords --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "elastic_resource_pool_name": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "start_time": 1,
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ListElasticResourcePoolScaleRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    返回数组长度
  items.[N].current_cu
    integer    扩缩容后CU
  items.[N].fail_reason
    string    失败原因
  items.[N].max_cu
    integer    最大Cu
  items.[N].min_cu
    integer    最小CU
  items.[N].origin_cu
    integer    扩缩容前CU
  items.[N].record_time
    integer    操作完成时间
  items.[N].status
    string    扩缩容成功或者失败的状态
  items.[N].target_cu
    integer    扩缩容预期CU
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "items": [
    {
      "current_cu": 16,
      "fail_reason": "Internal error, please contact technical support.",
      "max_cu": 64,
      "min_cu": 16,
      "origin_cu": 16,
      "record_time": 1650784624000,
      "status": "fail",
      "target_cu": 16
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0001",
  "error_msg": "endTime cannot be greater than 30 days from beginTime"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DLI.0003",
  "error_msg": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DLI.0002",
  "error_msg": "Not Found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DLI.0999",
  "error_msg": "Exception thrown in awaitResult: "
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
