# ShowHttp2Rpcs

查询http转rpc资源列表。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/enginemgr/gateways/{{gateway_id}}/http2Rpcs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --gateway_id
    required    string    path    网关实例id
```

## 请求示例

```bash
hcloud CSE ShowHttp2Rpcs --cli-profile=profileName --project_id=value --gateway_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    http2Rpc 总数。
  data.[N].gatewayId
    string    网关的ID。
  data.[N].pluginConfig
    object    传递给插件的配置。
  data.[N].name
    string    -
  data.[N].routeName
    string    路由的名称。
  data.[N].routeDestinationName
    string    目标路由的名称。
  data.[N].dubbo.service
    string    服务名。
  data.[N].dubbo.version
    string    版本号。
  data.[N].dubbo.group
    string    分组。
  data.[N].dubbo.methods.[N].serviceMethod
    string    服务方法。
  data.[N].dubbo.methods.[N].headersAttach
    string    附加请求头。
  data.[N].dubbo.methods.[N].httpMethods.[N]
    array<string>    http 方法。
  data.[N].dubbo.methods.[N].httpPath
    string    http 路径。
  data.[N].dubbo.methods.[N].params.[N].paramKey
    string    参数键。
  data.[N].dubbo.methods.[N].params.[N].paramSource
    string    参数来源。
  data.[N].dubbo.methods.[N].params.[N].paramType
    string    参数类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "dubbo": {
        "group": "string",
        "methods": [
          {
            "headersAttach": "string",
            "httpMethods": [
              "string"
            ],
            "httpPath": "string",
            "params": [
              {
                "paramKey": "string",
                "paramSource": "string",
                "paramType": "string"
              }
            ],
            "serviceMethod": "string"
          }
        ],
        "service": "string",
        "version": "string"
      },
      "gatewayId": "string",
      "name": "string",
      "pluginConfig": {},
      "routeDestinationName": "string",
      "routeName": "string"
    }
  ],
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
