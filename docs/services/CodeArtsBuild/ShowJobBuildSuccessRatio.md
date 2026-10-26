# ShowJobBuildSuccessRatio

查询构建成功率

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/report/ratio`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --interval
    required    integer    query    查询时间，查最近几天的。
  --job_id
    required    string    query    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
  --repository_name
    required    string    query    代码仓名称。
  --branch
    optional    string    query    代码仓分支名。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsBuild ShowJobBuildSuccessRatio --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild ShowJobBuildSuccessRatio --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "branch": "value",
    "interval": 1,
    "job_id": "value",
    "repository_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsBuild ShowJobBuildSuccessRatio --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.job_id
    string    任务ID
  result.branch
    string    分支
  result.total_success_count
    integer    构建成功总数
  result.total_count
    integer    构建总数
  result.total_success_ratio_fraction
    string    总成功比率分数
  result.every_day_report.[N].date
    string    日期
  result.every_day_report.[N].success_ratio
    integer    成功率
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "branch": "all",
    "every_day_report": [
      "string"
    ],
    "job_id": "901878212b1a49be9c1a1054c272762a",
    "total_count": 1,
    "total_success_count": 1,
    "total_success_ratio_fraction": "2/3"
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
