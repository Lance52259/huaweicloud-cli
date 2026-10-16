# ListRecyclingJob

查看回收站中删除的构建任务列表

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/job/recycling-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --page_no
    optional    integer    query    分页页码， 表示从此页开始查询， page_no大于等于1
  --page_size
    optional    integer    query    每页显示的条目数量，page_size小于等于100
  --search
    optional    string    query    搜索的任务名称
```

## 请求示例

```bash
hcloud CodeArtsBuild ListRecyclingJob --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    状态
  message
    string    消息
  err_code
    string    错误码
  result.keep_time
    integer    任务保留时间
  result.total
    integer    总数
  result.job_list.[N].job_id
    string    任务ID
  result.job_list.[N].job_name
    string    任务名称
  result.job_list.[N].project_id
    string    CodeArts项目ID
  result.job_list.[N].creator_name
    string    创建人
  result.job_list.[N].creator_id
    string    创建人ID
  result.job_list.[N].create_time
    string    创建时间
  result.job_list.[N].delete_time
    string    删除时间
  result.job_list.[N].create_time_stamp
    string    创建时间戳
  result.job_list.[N].delete_time_stamp
    string    删除时间戳
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "job_list": [
      {
        "create_time": "2024-09-20 14:38:49",
        "create_time_stamp": "1726814329",
        "creator_id": "ae22fd035f354cfa8d82a3f1c8940446",
        "creator_name": "testUser",
        "delete_time": "2024-09-23 17:40:55",
        "delete_time_stamp": "1727084455",
        "job_id": "c798139500d2456d82d95d108f182b5a",
        "job_name": "testJobName",
        "project_id": "b4d3971c3988463b865f6f920846149e",
        "project_name": null,
        "region": null
      }
    ],
    "keep_time": 29,
    "total": 1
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
