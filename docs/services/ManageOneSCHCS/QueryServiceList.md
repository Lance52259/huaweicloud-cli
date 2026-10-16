# QueryServiceList

该接口用于查询服务列表。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v3/services`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --type
    optional    string    query    服务类型，类型的值可以是compute,ec2, identity, image, network, 或volume。
```

## 请求示例

```bash
hcloud ManageOneSCHCS QueryServiceList --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iamcore_links.com/v3/services?type=compute"
  },
  "services": [
    {
      "description": "Compute service 5",
      "enabled": true,
      "id": "053d21d488d1463c818132d9d08fb617",
      "links": {
        "self": "https://iamcore_links.com/v3/services/053d21d488d1463c818132d9d08fb617"
      },
      "name": "compute5",
      "type": "compute"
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
