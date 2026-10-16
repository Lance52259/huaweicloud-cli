# ShowJobBuildTime

洞察构建时长

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/report/time`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CodeArtsBuild ShowJobBuildTime --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild ShowJobBuildTime --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud CodeArtsBuild ShowJobBuildTime --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.job_id
    string    任务ID
  result.avg_build_time
    number    平均构建时长
  result.max_build_time
    integer    最长时间
  result.min_build_time
    integer    最短时间
  result.chart.[N].daily_build_number
    string    构建每日编号
  result.chart.[N].build_number
    integer    构建编号
  result.chart.[N].build_time
    integer    步骤执行时长，单位s
  result.chart.[N].build_result
    string    构建结果
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "avg_build_time": 0,
    "chart": [
      {
        "build_number": 1,
        "build_result": "SUCCESS",
        "build_time": 20,
        "daily_build_number": "20200612.20"
      }
    ],
    "job_id": "f5af662119404ad187437cd272b5099b",
    "max_build_time": 542477536,
    "min_build_time": 542477536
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
