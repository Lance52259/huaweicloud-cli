# PublishExtension

插件发布

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v1/marketplace/extension/{{task_id}}/archiving`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-publisher-token
    optional    string    header    发布商凭证,x-publisher-token和X-Auth-Token必传一个
  --task_id
    required    string    path    任务id
  --type
    required    integer    body    任务类型
```

## 请求示例

```bash
hcloud CloudIDE PublishExtension --cli-profile=profileName --task_id=value --type=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    object    返回值
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "extensionId": "5236426b-c2c0-4221-8d4b-bad03c1d51c2",
    "firstUpload": true
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
