# ShowExpireAutoScanConfig

查询自动扫描配置

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/scan-expire-keys/autoscan-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
```

## 请求示例

```bash
hcloud DCS ShowExpireAutoScanConfig --cli-profile=profileName --project_id=value --instance_id=value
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
  "enable_auto_scan": false,
  "first_scan_at": null,
  "instance_id": "162d315d-a67d-4ba1-8ca5-8d0e95c5bf7c",
  "interval": null,
  "scan_keys_count": null,
  "timeout": null,
  "updated_at": null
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
