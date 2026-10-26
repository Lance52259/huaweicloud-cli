# ListUsersKey

根据问卷ID小程序标识获取对应用户标识

- 云服务：Expert（Expert）
- 接口版本：v1
- 请求方式：`GET /v1/paper/{{paper_id}}/applet/{{applet_key}}/users-key`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Expert ListUsersKey --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Expert ListUsersKey --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Expert ListUsersKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
