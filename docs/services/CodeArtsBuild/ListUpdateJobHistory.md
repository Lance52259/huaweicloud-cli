# ListUpdateJobHistory

获取修改历史

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/job/{{job_id}}/history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    构建的任务ID；
    编辑构建任务时，浏览器URL末尾的32位数字、字母组合的字符串。
  --page_no
    optional    integer    query    分页页码， 表示从此页开始查询， page_no大于等于1
  --page_size
    optional    integer    query    每页显示的条目数量，page_size小于等于100
```

## 请求示例

```bash
hcloud CodeArtsBuild ListUpdateJobHistory --cli-profile=profileName --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态
  error
    object    错误
  result.job_update_records.[N].id
    string    修改编号
  result.job_update_records.[N].update_number
    integer    更新编号
  result.job_update_records.[N].update_type
    string    类型
  result.job_update_records.[N].user_id
    string    用户id
  result.job_update_records.[N].user_name
    string    用户名
  result.job_update_records.[N].nick_name
    string    昵称
  result.job_update_records.[N].update_at
    integer    更新时间
  result.total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "job_update_records": [
      {
        "id": "502248950",
        "nick_name": "testUser",
        "update_at": 1726393693000,
        "update_number": 2,
        "update_type": "UPDATE",
        "user_id": "ae22fd035f354cfa8d82a3f1c8940446",
        "user_name": "testUser"
      }
    ],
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
