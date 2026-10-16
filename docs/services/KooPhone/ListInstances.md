# ListInstances

实例批量查询。
调用此api的前提条件是租户需要先购买koophone云手机实例。
接口返回租户下所有实例信息。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`GET /v1/instances/batch-query`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --page_no
    required    string    query    -
  --page_size
    required    string    query    -
  --x-request-id
    required    string    query    消息跟踪唯一id
  --instance_id
    optional    string    query    -
  --instance_name
    optional    string    query    -
  --order
    optional    string    query    排序类型：desc 倒序, asc 正序
  --order_by
    optional    string    query    排序字段
  --pool_name
    optional    string    query    节点组名称
  --pool_scene_tag
    optional    string    query    CLOUD_APP 云应用， CLOUD_PHONE云手机
  --query_end_time
    optional    string    query    查询结束时间，UTC时间，格式2023-08-15 14:30:45
  --query_start_time
    optional    string    query    查询开始时间，UTC时间，格式2023-08-15 14:30:45
```

## 请求示例

1. 执行 `hcloud KooPhone ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooPhone ListInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "instance_id": "value",
    "instance_name": "value",
    "order": "value",
    "order_by": "value",
    "page_no": "value",
    "page_size": "value",
    "pool_name": "value",
    "pool_scene_tag": "value",
    "query_end_time": "value",
    "query_start_time": "value",
    "x-request-id": "value"
  }
}
```

```bash
hcloud KooPhone ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.result.[N].instance_id
    string    实例id
  data.result.[N].instance_name
    string    实例名称
  data.result.[N].region
    string    区域，cn-north-4
  data.result.[N].instance_sku
    string    实例规格，如专业版 | 8 核 | 16GB | 10GB 存储 | 最高分辨率 720p
  data.result.[N].frozen_status
    integer    冻结状态
  data.result.[N].running_status
    integer    运行状态
  data.result.[N].login_status
    integer    -
  data.result.[N].assign_status
    integer    -
  data.result.[N].assign_user
    string    -
  data.result.[N].billing_mode
    string    -
  data.result.[N].project_id
    string    -
  data.result.[N].project_name
    string    -
  data.result.[N].phone_id
    string    -
  data.result.[N].member_name
    string    -
  data.result.[N].account_name
    string    -
  data.result.[N].region_name
    string    -
  data.result.[N].region_name_en
    string    -
  data.result.[N].backup_status
    integer    备份状态（0:准备中；1:执行中；2:成功；3:失败；4:其他）
  data.result.[N].backup_time
    string    备份状态 发生时间
  data.result.[N].restore_status
    integer    还原状态（0:准备中; 1:执行中；2:成功；3:失败;  4:其他）
  data.result.[N].restore_time
    string    还原状态 发生时间
  data.page_no
    integer    -
  data.page_size
    integer    -
  data.total_count
    integer    -
  data.error_code
    string    -
  data.error_msg
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
