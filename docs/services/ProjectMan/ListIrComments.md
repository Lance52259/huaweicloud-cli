# ListIrComments

查询IR的评论

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/programs/{{program_id}}/irs/{{ir_id}}/comments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ir_id
    required    string    path    IR的id
  --program_id
    required    string    path    项目空间id
  --limit
    optional    integer    query    一次返回的数据,最小1,最大100
  --offset
    optional    integer    query    查询偏移量
```

## 请求示例

1. 执行 `hcloud ProjectMan ListIrComments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListIrComments --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "ir_id": "value",
    "program_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud ProjectMan ListIrComments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  comments.[N].comment_id
    string    评论id
  comments.[N].comment
    string    评论内容
  comments.[N].creator.gender
    string    性别
  comments.[N].creator.user_id
    string    用户uuid
  comments.[N].creator.user_name
    string    用户名
  comments.[N].creator.nick_name
    string    昵称
  comments.[N].creator.domain_id
    string    租户uuid
  comments.[N].creator.domain_name
    string    租户名
  comments.[N].created_time
    integer    创建时间
  comments.[N].updater.gender
    string    性别
  comments.[N].updater.user_id
    string    用户uuid
  comments.[N].updater.user_name
    string    用户名
  comments.[N].updater.nick_name
    string    昵称
  comments.[N].updater.domain_id
    string    租户uuid
  comments.[N].updater.domain_name
    string    租户名
  comments.[N].updated_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "comments": [
    {
      "comment": "示例评论",
      "comment_id": "1234567890123456789",
      "created_time": 1626680225895,
      "creator": "string",
      "updated_time": 1626680225895,
      "updater": "string"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
