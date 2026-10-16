# UpdateNotice

更新通知

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v3/jobs/notice/{{job_id}}/update`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
  --enabled_event_type_names.[N]
    required    array<string>    body    开启的通知的种类
  --notice_type
    required    string    body    通知类型
  --param_config
    optional    string    body    通知参数配置
  --send_switch
    optional    string    body    是否开启消息通知。
  --use_project_notice
    optional    string    body    是否使用项目级消息通知设置。
```

## 请求示例

1. 执行 `hcloud CodeArtsBuild UpdateNotice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild UpdateNotice --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enabled_event_type_names": [
      {}
    ],
    "notice_type": "value",
    "param_config": "value",
    "send_switch": "value",
    "use_project_notice": "value"
  },
  "path": {
    "job_id": "value"
  }
}
```

```bash
hcloud CodeArtsBuild UpdateNotice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    返回错误信息
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "job_id": "db8467d972cc47f7a1bd2a3a3e77596a"
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
