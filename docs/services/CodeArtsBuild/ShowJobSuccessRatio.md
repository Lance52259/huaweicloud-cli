# ShowJobSuccessRatio

根据开始时间和结束时间查看构建任务的构建成功率

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v3/jobs/{{job_id}}/success-ratio`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
  --end_time
    required    string    query    区间结束时间，格式yyyy-MM-dd。
  --start_time
    required    string    query    区间开始时间，格式yyyy-MM-dd。
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowJobSuccessRatio --cli-profile=profileName --job_id=value --end_time=value --start_time=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success_count
    integer    任务成功构建次数
  total_count
    integer    任务构建总次数
  success_ratio
    number    任务成功率,精确到小数点后两位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "success_count": 2,
  "success_ratio": 0.67,
  "total_count": 3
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
