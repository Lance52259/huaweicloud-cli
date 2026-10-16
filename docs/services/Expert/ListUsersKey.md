# ListUsersKey

根据问卷ID小程序标识获取对应用户标识

- 云服务：Expert（Expert）
- 接口版本：v1
- 请求方式：`GET /v1/paper/{{paper_id}}/applet/{{applet_key}}/users-key`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --applet_key
    required    string    path    小程序标识
  --paper_id
    required    string    path    问卷ID
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    偏移量,表示从此偏移量开始查询， offset大于等于0
```

## 请求示例

1. 执行 `hcloud Expert ListUsersKey --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Expert ListUsersKey --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "applet_key": "value",
    "paper_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Expert ListUsersKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数据总条数
  users_key.[N]
    array<string>    用户标识
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "applet_users_key": {
    "count": 3,
    "users_key": [
      "share",
      "share1",
      "share2"
    ]
  }
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "EXPERT.00000002",
  "error_msg": "用户不在白名单内"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "EXPERT.00000001",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
