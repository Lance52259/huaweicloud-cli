# ExecuteJob

执行构建任务

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v1/job/execute`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsBuild ExecuteJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild ExecuteJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "job_id": "f5af662119404ad187437cd272b5099b",
    "parameter": [
      {
        "name": "codeBranch",
        "value": "master"
      }
    ],
    "scm": {
      "build_commit_id": "f5af662119404ad187437cd272b5099b",
      "build_tag": "build_tag_test"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsBuild ExecuteJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
