# SaveTaskSetting

保存任务配置

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/projects/{{service_id}}/task/settings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --is_long_run
    optional    string    body    是否长期运行
  --max_running_time
    optional    integer    body    自定义时长
```

## 请求示例

```bash
hcloud Cloudtest SaveTaskSetting --cli-profile=profileName --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  max_running_time
    integer    自定义时长
  is_long_run
    string    是否长期运行
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"ok\",\n    \"result\": {\n        \"id\": \"a31b56360147474e961cb45ca3d9f22f\",\n        \"is_long_run\": \"1\"\n    }\n}"
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
