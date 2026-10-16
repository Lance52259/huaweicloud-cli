# QueryEndpointList

该接口用于查询终端节点列表，提供服务访问入口。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v3/endpoints`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --interface
    optional    string    query    过滤终端节点平面，类型取值可以是public，internal或admin
  --service_id
    optional    string    query    过滤服务id
```

## 请求示例

```bash
hcloud ManageOneSCHCS QueryEndpointList --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoints": [
    {
      "enabled": true,
      "id": "162277d696f54cf592f19b569f85d158",
      "interface": "public",
      "links": {
        "self": "https://iamcore_links.com/v3/endpoints/162277d696f54cf592f19b569f85d158"
      },
      "region": null,
      "region_id": null,
      "service_id": "053d21d488d1463c818132d9d08fb617",
      "url": "https://10.185.190.104:7443/v3"
    }
  ],
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iamcore_links.com/v3/endpoints?service_id=053d21d488d1463c818132d9d08fb617\u0026interface=public"
  }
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
