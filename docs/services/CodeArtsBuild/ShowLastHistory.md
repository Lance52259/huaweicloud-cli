# ShowLastHistory

查询指定代码仓库最近一次成功的构建历史

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v3/jobs/{{project_id}}/last-history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --repository_name
    required    string    query    代码仓库名，不支持中文
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowLastHistory --cli-profile=profileName --project_id=value --repository_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  record_id
    string    构建记录id--唯一key
  job_id
    string    构建任务ID
  job_name
    string    构建任务名称
  build_number
    integer    构建编号
  start_time
    string    构建开始时间
  end_time
    string    构建结束时间
  result
    string    构建执行结果
  commit_id
    string    commitId
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "build_number": 16,
  "commit_id": "e311c54476e0e536f0ecdeeba8dc184216fa2057",
  "end_time": "2021-07-22T16:27:15+08:00",
  "job_id": "37be03edd1da430c8079504d546cc499",
  "job_name": "测试任务01",
  "record_id": "20210722.16",
  "result": "SUCCESS",
  "start_time": "2021-07-22T16:26:52+08:00"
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
