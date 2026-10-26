# BatchAddProgramMembers

批量添加成员

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/programs/{{program_id}}/members`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --program_id
    required    string    path    项目空间id（提出或归属），32位的uuid
  --members.[N].role_id
    optional    string    body    角色id
  --members.[N].user_id
    optional    string    body    用户id
```

## 请求示例

```bash
hcloud ProjectMan BatchAddProgramMembers --cli-profile=profileName --program_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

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
