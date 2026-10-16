# DownloadApplicationCode

下载模板产物。

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v1/application-codes`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型，缺省值为“zh-cn”。
    
    枚举值：
    - zh-cn：中文
    - en-us：英文
  --job_id
    required    string    query    任务id。
```

## 请求示例

```bash
hcloud DevStar DownloadApplicationCode --cli-profile=profileName --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
        -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "HDN.1001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "HDN.1001",
  "error_msg": "权限错误"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "HDN.1001",
  "error_msg": "权限错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
