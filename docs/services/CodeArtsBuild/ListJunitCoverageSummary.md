# ListJunitCoverageSummary

获取单元测试覆盖率报告列表

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/report/junit/coverage/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --build_no
    required    integer    query    构建任务的构建编号，从1开始，每次构建递增1
  --job_id
    required    string    query    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
```

## 请求示例

```bash
hcloud CodeArtsBuild ListJunitCoverageSummary --cli-profile=profileName --build_no=1 --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.unit_summary_list.[N].job_id
    string    任务ID
  result.unit_summary_list.[N].build_no
    integer    构建任务的构建编号，从1开始，每次构建递增1
  result.unit_summary_list.[N].stage_name
    string    stage名称
  result.unit_summary_list.[N].root_id
    string    资源ID，下载覆盖率报告时使用
  result.unit_summary_list.[N].region
    string    租户所在region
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
    "unit_summary_list": [
      {
        "build_no": 1,
        "job_id": "c798139500d2456d82d95d108f182b5a",
        "region": "cn-north-7",
        "root_id": "bc94b6f4-b355-41ca-862a-bfe0e60d4f9f",
        "stage_name": "stage3"
      }
    ]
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
