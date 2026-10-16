# ShowExtensionTestingResult

获取插件检测结果

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`GET /v1/marketplace/extension/{{task_id}}/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-publisher-token
    optional    string    header    发布商凭证,x-publisher-token和X-Auth-Token必传一个
  --task_id
    required    string    path    任务id
```

## 请求示例

```bash
hcloud CloudIDE ShowExtensionTestingResult --cli-profile=profileName --task_id=value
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
    "basicInformation": {
      "extension_brief_info": {
        "description": "Debug for AOC SSP",
        "displayName": "bigfile upload test",
        "identifier": "lemontree.big-file-test",
        "logUrl": "https://cnnorth6-dev-cloudide.obs.cn-north-6.myhuaweicloud.com:443/upload/d6cbb007-4071-4bce-921f-538e78ce4859/icon.png?AccessKeyId=7JLQBTJ2B3TEYUIF00FF\u0026Expires=1676272349\u0026Signature=lT9YyiqQddPYYmaVoJ9hgvdGed8%3D",
        "platform": "codearts ide online",
        "publisherSnake": {
          "display_name": "lemontree",
          "publisher_id": "c45c552c14b94e0889e0346090688ad9",
          "publisher_name": "lemontree"
        },
        "version": "0.0.1"
      },
      "extension_version_compare": "NULL_VERSION",
      "status": "success"
    },
    "file": {
      "status": "success"
    },
    "security": {
      "status": "success"
    }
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
