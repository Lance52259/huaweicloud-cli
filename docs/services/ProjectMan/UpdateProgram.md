# UpdateProgram

修改项目空间信息

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v4/programs/{{program_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --program_id
    required    string    path    项目空间id（提出或归属），32位的uuid
  --description
    optional    string    body    项目空间描述
  --name
    optional    string    body    项目空间名称
```

## 请求示例

```bash
hcloud ProjectMan UpdateProgram --cli-profile=profileName --program_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  program_id
    string    项目空间uuid
  name
    string    项目空间名称
  description
    string    项目空间描述
  owner.gender
    string    性别
  owner.user_id
    string    用户uuid
  owner.user_name
    string    用户名
  owner.nick_name
    string    昵称
  owner.domain_id
    string    租户uuid
  owner.domain_name
    string    租户名
  creator.gender
    string    性别
  creator.user_id
    string    用户uuid
  creator.user_name
    string    用户名
  creator.nick_name
    string    昵称
  creator.domain_id
    string    租户uuid
  creator.domain_name
    string    租户名
  created_time
    integer    创建时间
  updated_time
    integer    更新时间
  is_archived
    boolean    归档状态, true 已归档， false 未归档
  is_watched
    boolean    是否关注，false 未关注， true 已关注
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
