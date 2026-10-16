# ListBlockchains

查询当前项目下所有服务实例的简要信息

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/blockchains`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud BCS ListBlockchains --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  blockchains.[N].id
    string    服务实例ID
  blockchains.[N].name
    string    服务实例名称
  count
    integer    实例总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "blockchains": [
    {
      "id": "b268e1ca-b5c2-28f1-1e57-f571e14ecdbd",
      "name": "marbles"
    },
    {
      "id": "75022dfb-e186-539e-cbc7-14020c934dd0",
      "name": "bcs-api"
    },
    {
      "id": "04a33954-c707-4ab5-9d1a-b5e37624e56e",
      "name": "bcs-orgs"
    },
    {
      "id": "4265b6ac-c7fd-b851-7dbc-1572364da341",
      "name": "bcs-dz8lo7"
    }
  ],
  "count": 3
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "BCS.4006005",
  "error_msg": "keyType error, keyType: blok not supported"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "BCS.4010401",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "BCS.4030403",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "BCS.4040404",
  "error_msg": "Not Found:the url is not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCS.5000500",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
