# QueryAgency

该接口用来获取指定条件下的委托列表信息。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v3.0/OS-AGENCY/agencies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    query    当前租户的ID。
  --name
    optional    string    query    委托的名称。
```

## 请求示例

```bash
hcloud ManageOneSCHCS QueryAgency --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agencies": [
    {
      "create_time": "2017-01-04T09:09:15.000000",
      "description": " testsfdas ",
      "domain_id": "0ae9c6993a2e47bb8c4c7a9bb8278d61",
      "duration": null,
      "expire_time": null,
      "id": "afca8ddf2e92469a8fd26a635da5206f",
      "name": "exampleagency",
      "trust_domain_id": "b3f266d0c08544a0859740de8b84e850",
      "trust_domain_name": "exampledomain"
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": {
    "code": 401,
    "message": "token is not found or expired.",
    "title": "Unauthorized"
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": 403,
    "message": "You are not authorized to perform the requested action: identity:list_agencies",
    "title": "Forbidden"
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_msg": "404 Route Not Found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": {
    "code": 500,
    "message": "Internal Exception",
    "title": "Internal Server Error"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
