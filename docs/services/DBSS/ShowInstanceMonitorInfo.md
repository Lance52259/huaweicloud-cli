# ShowInstanceMonitorInfo

获取实例监控数据

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/audit/{{instance_id}}/system/monitorinfo`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过查询实例列表接口ID字段获取
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口值为准，字符长度32-64。
    **默认取值**：
    不涉及
  --time.end_time
    optional    string    body    结束时间
  --time.start_time
    optional    string    body    开始时间
  --time.time_range
    optional    string    body    时间范围
    - HALF_HOUR：半小时
    - HOUR：1小时
    - THREE_HOUR：3小时
    - TWELVE_HOUR：12小时
    - DAY：1天
    - WEEK：1周
    - MONTH：1个月
```

## 请求示例

1. 执行 `hcloud DBSS ShowInstanceMonitorInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS ShowInstanceMonitorInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "time": {
      "end_time": "value",
      "start_time": "value",
      "time_range": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DBSS ShowInstanceMonitorInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  disk_infos.data_available
    number    数据盘可用量
  disk_infos.data_total
    number    数据盘总容量
  disk_infos.data_use_percent
    integer    数据盘使用百分比
  disk_infos.id
    string    记录ID
  disk_infos.swap_available
    number    临时目录可用量
  disk_infos.swap_total
    number    临时目录总容量
  disk_infos.swap_use_percent
    integer    临时目录使用百分比
  disk_infos.system_available
    number    系统盘可用量
  disk_infos.system_total
    number    系统盘容量
  disk_infos.system_use_percent
    integer    系统盘使用百分比
  disk_infos.time
    string    记录时间
  system_infos.[N].cpu_use
    number    CPU使用量
  system_infos.[N].id
    string    记录ID
  system_infos.[N].mem_use
    number    内存使用量
  system_infos.[N].time
    string    记录时间
  traffic_infos.[N].id
    string    记录ID
  traffic_infos.[N].rxmegabytes
    number    每秒钟接收字节数
  traffic_infos.[N].time
    string    记录时间
  traffic_infos.[N].txmegabytes
    number    每秒钟发送字节数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disk_infos": {
    "data_available": 955.56,
    "data_total": 1006.85,
    "data_use_percent": 5,
    "id": null,
    "swap_available": 0,
    "swap_total": 0,
    "swap_use_percent": 0,
    "system_available": 13.47,
    "system_total": 18.59,
    "system_use_percent": 28,
    "time": "2025-08-19 14:50:00"
  },
  "system_infos": [
    {
      "cpu_use": 1,
      "id": null,
      "mem_use": 43.39,
      "time": "2025-08-18 16:00:00-2025-08-18 16:37:17"
    },
    {
      "cpu_use": 1,
      "id": null,
      "mem_use": 43.38,
      "time": "2025-08-18 16:37:17-2025-08-18 17:14:34"
    }
  ],
  "traffic_infos": [
    {
      "id": null,
      "rxmegabytes": 0.0125,
      "time": "2025-08-18 16:00:00-2025-08-18 16:37:17",
      "txmegabytes": 0.0125
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
