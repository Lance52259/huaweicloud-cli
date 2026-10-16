# ShowPageAssetListResult

资产列表

- 云服务：DCOS（DCOS）
- 接口版本：v1
- 请求方式：`POST /v1/assets`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    body    每页条目数量
  --offset
    required    integer    body    偏移量
  --asset_sn_list.[N]
    optional    array<string>    body    资产序列号
  --asset_type.[N]
    optional    array<string>    body    资产大类
  --end_first_inbound_time
    optional    string    body    首次入库时间搜索结束时间
  --model
    optional    string    body    资产模型
  --name
    optional    string    body    资产名称
  --start_first_inbound_time
    optional    string    body    首次入库时间搜索起始时间
```

## 请求示例

1. 执行 `hcloud DCOS ShowPageAssetListResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCOS ShowPageAssetListResult --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_sn_list": [
      {}
    ],
    "asset_type": [
      {}
    ],
    "end_first_inbound_time": "value",
    "limit": 1,
    "model": "value",
    "name": "value",
    "offset": 1,
    "start_first_inbound_time": "value"
  }
}
```

```bash
hcloud DCOS ShowPageAssetListResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  assets.[N].asset_sn
    string    资产sn
  assets.[N].name
    string    资产名称
  assets.[N].model
    string    资产类型
  assets.[N].asset_type
    string    资产大类
  assets.[N].max_type_cn_name
    string    资产大类-中文
  assets.[N].max_type_en_name
    string    资产大类-英文
  assets.[N].asset_status
    string    资产状态
  assets.[N].dc_name
    string    dc名称
  assets.[N].dc_code
    string    dc编码
  assets.[N].room_name
    string    房间名称
  assets.[N].room_code
    string    机房编码
  assets.[N].rack_id
    string    机柜编码
  assets.[N].first_inbound_time
    string    首次入库时间
  assets.[N].outbound_time
    string    出库时间
  assets.[N].inbound_time
    string    入库时间
  assets.[N].mount_sn
    string    支架sn
  pagination.total
    integer    总数
  pagination.offset
    integer    偏移量
  pagination.limit
    integer    每页显示的条目
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "assets": [
    {
      "asset_status": "string",
      "asset_type": "string",
      "business_label": "string",
      "current_desc": "string",
      "dc_code": "string",
      "dc_name": "string",
      "delivery_time": "string",
      "end_u_pos": "string",
      "first_inbound_time": "string",
      "health_status": "string",
      "id": "string",
      "inbound_time": "string",
      "maintenance": {
        "cus_care_expiration_time": "string",
        "cus_care_start_time": "string",
        "cus_is_care": "string"
      },
      "max_type_cn_name": "string",
      "max_type_en_name": "string",
      "min_type_cn_name": "string",
      "min_type_en_name": "string",
      "offline_time": "string",
      "online_time": "string",
      "outbound_time": "string",
      "pos_id": "string",
      "rack_id": "string",
      "room_ci_name": "string",
      "room_name": "string",
      "room_num_id": "string",
      "sn": "string",
      "start_u_pos": "string",
      "type": "string"
    }
  ],
  "code": "string",
  "message": "string",
  "pagination": {
    "limit": 2000,
    "offset": 20000,
    "total": 200000
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
