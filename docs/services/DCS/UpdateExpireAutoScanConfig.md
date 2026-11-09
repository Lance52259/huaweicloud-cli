# UpdateExpireAutoScanConfig

修改自动扫描配置

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/scan-expire-keys/autoscan-config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DCS UpdateExpireAutoScanConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS UpdateExpireAutoScanConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "enable_auto_scan": true,
    "first_scan_at": "2023-02-07T15:00:05.000Z",
    "interval": 86400,
    "scan_keys_count": 10,
    "timeout": 172800
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCS UpdateExpireAutoScanConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
