# UpdateNotice

更新通知

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v3/jobs/notice/{{job_id}}/update`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsBuild UpdateNotice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild UpdateNotice --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "enabled_event_type_names": [
      {}
    ],
    "notice_type": "message",
    "param_config": "param_example",
    "send_switch": true,
    "use_project_notice": false
  },
  "path": {
    "job_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsBuild UpdateNotice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
