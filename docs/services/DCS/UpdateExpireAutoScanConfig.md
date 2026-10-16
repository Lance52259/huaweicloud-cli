# UpdateExpireAutoScanConfig

修改自动扫描配置

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/scan-expire-keys/autoscan-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --enable_auto_scan
    optional    boolean    body    启用自动扫描
  --first_scan_at
    optional    string    body    首次扫描时间，例如：2023-07-07T15:00:05.000
  --interval
    optional    integer    body    间隔时间(秒)
  --scan_keys_count
    optional    integer    body    扫描密钥计数
  --timeout
    optional    integer    body    超时时间(秒)
```

## 请求示例

1. 执行 `hcloud DCS UpdateExpireAutoScanConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS UpdateExpireAutoScanConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enable_auto_scan": true,
    "first_scan_at": "value",
    "interval": 1,
    "scan_keys_count": 1,
    "timeout": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DCS UpdateExpireAutoScanConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例ID
  enable_auto_scan
    boolean    是否开启自动扫描
  first_scan_at
    string    首次扫描时间，例如：2023-07-07T15:00:05.000
  interval
    integer    间隔时间(秒)
  timeout
    integer    超时时间(秒)
  scan_keys_count
    integer    扫描数
  updated_at
    string    更新时间，例如：2023-06-15T06:20:13.283Z
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enable_auto_scan": true,
  "first_scan_at": "2023-06-13T21:00:00.000Z",
  "instance_id": "162d315d-a67d-4ba1-8ca5-8d0e95c5bf7c",
  "interval": 86400,
  "scan_keys_count": 10,
  "timeout": 172800,
  "updated_at": "2023-06-13T13:13:12.685Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "111400063",
  "error_msg": "Invalid {0} parameter in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
