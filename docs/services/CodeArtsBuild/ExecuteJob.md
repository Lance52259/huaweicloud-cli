# ExecuteJob

执行构建任务

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v1/job/execute`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    body    构建任务ID；编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串
  --parameter.[N].name
    optional    string    body    参数名称
  --parameter.[N].value
    optional    string    body    参数值
  --scm.build_commit_id
    optional    string    body    代码提交ID
  --scm.build_tag
    optional    string    body    代码Tag
```

## 请求示例

1. 执行 `hcloud CodeArtsBuild ExecuteJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild ExecuteJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "job_id": "value",
    "parameter": [
      {
        "name": "value",
        "value": "value"
      }
    ],
    "scm": {
      "build_commit_id": "value",
      "build_tag": "value"
    }
  }
}
```

```bash
hcloud CodeArtsBuild ExecuteJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  octopus_job_name
    string    临时任务名称
  actual_build_number
    string    实际构建次数
  daily_build_number
    string    构建每日编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actual_build_number": "20",
  "daily_build_number": "20200612.20",
  "octopus_job_name": "j_Oaqg..."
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
