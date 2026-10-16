# DownloadRealTimeLog

下载构建实时日志

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v3/jobs/{{job_id}}/{{build_no}}/real-time-log`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --build_no
    required    integer    path    构建任务的构建编号，从1开始，每次构建递增1
  --job_id
    required    string    path    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
  --offset
    required    integer    query    偏移量，传入前一次请求返回的offset
  --length
    optional    integer    query    可控制返回内容长度，默认值为1000000
```

## 请求示例

1. 执行 `hcloud CodeArtsBuild DownloadRealTimeLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild DownloadRealTimeLog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "build_no": 1,
    "job_id": "value"
  },
  "query": {
    "length": 1,
    "offset": 1
  }
}
```

```bash
hcloud CodeArtsBuild DownloadRealTimeLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.has_more_data
    boolean    是否还有剩余日志标识
  result.offset
    integer    偏移量，可用于下一次请求
  result.content
    string    返回日志内容，可能会空，请再次请求
  result.current_offset
    integer    当前请求偏移量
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
    "content": "[2023/12/21 15:44:18.743 GMT+08:00] [INFO] Building jar: ***//target/server-1.0.jar\\n[2023/12/21 15:44:18.744 GMT+08:00] [INFO] ------------------------------------------------------------------------\\n[2023/12/21 15:44:18.744 GMT+08:00] [INFO] BUILD SUCCESS\\n[2023/12/21 15:44:18.744 GMT+08:00] [INFO] ------------------------------------------------------------------------\\n[2023/12/21 15:44:18.744 GMT+08:00] [INFO] Total time: 5.408 s\\n[2023/12/21 15:44:18.744 GMT+08:00] [INFO] Finished at: 2023-12-21T15:44:18+08:00\\n[2023/12/21 15:44:18.744 GMT+08:00] [INFO] ------------------------------------------------------------------------\\n[2023/12/21 15:44:18.793 GMT+08:00] [INFO] [Maven构建:external_post_maven] : 该步骤开始执行。\\n[2023/12/21 15:44:18.796 GMT+08:00] [INFO] [Maven构建:external_post_maven] : 参数初始化成功。\\n[2023/12/21 15:44:18.796 GMT+08:00] [INFO] [Maven构建:external_post_maven] : 插件上下文初始化成功。\\n[2023/12/21 15:44:18.797 GMT+08:00] [INFO] [Maven构建:external_post_maven] : 该步骤执行完成。\\n[2023/12/21 15:44:18.842 GMT+08:00] $ docker stop --time=1 8db533bfed323ffeb24d4698b65af3b4d6f138c9e7c0297ee9e33442648b87ea\\n",
    "current_offset": 121768,
    "has_more_data": true,
    "offset": 126548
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
