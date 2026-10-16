# ShowPublishStatus

查询API发布状态

- 云服务：APIExplorer（APIExplorer）
- 接口版本：v1
- 请求方式：`GET /v1/open-apis/publish/status`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --task_id
    required    string    query    发布API任务ID
```

## 请求示例

```bash
hcloud APIExplorer ShowPublishStatus --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    发布API任务状态
  error_msg
    string    当status为failure时的错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_msg": "",
  "status": "in_process"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIEXPLORER.1000",
  "error_msg": "The system is busy. Please try again later"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Token expired."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIEXPLORER.1042",
  "error_msg": "You do not have the operation permissions."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIEXPLORER.1041",
  "error_msg": "resource does not exist"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
