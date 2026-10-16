# ModifyHttp2Rpc

修改http转rpc方法。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/enginemgr/gateways/{{gateway_id}}/http2Rpcs/{{http2Rpc_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --gateway_id
    required    string    path    网关实例id
  --http2Rpc_id
    required    string    path    http2Rpc id
  --dubbo.group
    optional    string    body    分组。
  --dubbo.methods.[N].headersAttach
    optional    string    body    附加请求头。
  --dubbo.methods.[N].httpMethods.[N]
    optional    array<string>    body    http 方法。
  --dubbo.methods.[N].httpPath
    optional    string    body    http 路径。
  --dubbo.methods.[N].params.[N].paramKey
    optional    string    body    参数键。
  --dubbo.methods.[N].params.[N].paramSource
    optional    string    body    参数来源。
  --dubbo.methods.[N].params.[N].paramType
    optional    string    body    参数类型。
  --dubbo.methods.[N].serviceMethod
    optional    string    body    服务方法。
  --dubbo.service
    optional    string    body    服务名。
  --dubbo.version
    optional    string    body    版本号。
  --gatewayId
    optional    string    body    网关的ID。
  --name
    optional    string    body    -
  --pluginConfig
    optional    object    body    传递给插件的配置。
  --routeDestinationName
    optional    string    body    目标路由的名称。
  --routeName
    optional    string    body    路由的名称。
```

## 请求示例

1. 执行 `hcloud CSE ModifyHttp2Rpc --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE ModifyHttp2Rpc --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dubbo": {
      "group": "value",
      "methods": [
        {
          "headersAttach": "value",
          "httpMethods": [
            {}
          ],
          "httpPath": "value",
          "params": [
            {
              "paramKey": "value",
              "paramSource": "value",
              "paramType": "value"
            }
          ],
          "serviceMethod": "value"
        }
      ],
      "service": "value",
      "version": "value"
    },
    "gatewayId": "value",
    "name": "value",
    "pluginConfig": "value",
    "routeDestinationName": "value",
    "routeName": "value"
  },
  "path": {
    "gateway_id": "value",
    "http2Rpc_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSE ModifyHttp2Rpc --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  gatewayId
    string    网关的ID。
  pluginConfig
    object    传递给插件的配置。
  name
    string    -
  routeName
    string    路由的名称。
  routeDestinationName
    string    目标路由的名称。
  dubbo.service
    string    服务名。
  dubbo.version
    string    版本号。
  dubbo.group
    string    分组。
  dubbo.methods.[N].serviceMethod
    string    服务方法。
  dubbo.methods.[N].headersAttach
    string    附加请求头。
  dubbo.methods.[N].httpMethods.[N]
    array<string>    http 方法。
  dubbo.methods.[N].httpPath
    string    http 路径。
  dubbo.methods.[N].params.[N].paramKey
    string    参数键。
  dubbo.methods.[N].params.[N].paramSource
    string    参数来源。
  dubbo.methods.[N].params.[N].paramType
    string    参数类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
