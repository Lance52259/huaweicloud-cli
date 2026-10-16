# ListProgramMembers

查询项目空间成员列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/programs/{{program_id}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --program_id
    required    string    path    项目空间id（提出或归属），32位的uuid
  --limit
    optional    integer    query    查询最大为100
  --offset
    optional    integer    query    查询偏移量
  --search
    optional    string    query    过滤条件，模糊过滤 用户名，用户昵称，租户名
```

## 请求示例

1. 执行 `hcloud ProjectMan ListProgramMembers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListProgramMembers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "program_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "search": "value"
  }
}
```

```bash
hcloud ProjectMan ListProgramMembers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  members.[N].program_id
    string    项目空间id
  members.[N].user_id
    string    用户id
  members.[N].user_name
    string    用户名
  members.[N].role_name
    string    角色名称,系统默认创建的角色有，admin 项目空间所有者  manager 空间管理者, member 空间普通成员
  members.[N].role_id
    string    角色id
  members.[N].domain_name
    string    租户名
  members.[N].domain_id
    string    租户id
  members.[N].nick_name
    string    昵称
  members.[N].user_type
    string    用户类型 User（华为云）|Federation（云联邦）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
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
