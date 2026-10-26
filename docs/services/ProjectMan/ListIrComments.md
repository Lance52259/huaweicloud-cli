# ListIrComments

查询IR的评论

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/programs/{{program_id}}/irs/{{ir_id}}/comments`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan ListIrComments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListIrComments --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan ListIrComments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
