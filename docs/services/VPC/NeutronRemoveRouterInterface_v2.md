# NeutronRemoveRouterInterface

删除路由器接口。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`PUT /v2.0/routers/{{router_id}}/remove_router_interface`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --router_id
    required    string    path    路由器ID
  --port_id
    optional    string    body    功能说明：路由器添加（或删除）接口请求参数port对应的id
    约束：
     - 使用端口的时候，端口上有且只有一个IP地址
     - subnet_id与port_id其中之一必须指定
  --subnet_id
    optional    string    body    功能说明：路由器添加（或删除）接口请求参数subnet对应的id
    约束：
     - 使用子网的时候，子网上必须配置gatewayIP地址
     - "provider:network_type"为"geneve"的网络不可以添加路由器
     - subnet_id与port_id其中之一必须指定。
```

## 请求示例

```bash
hcloud VPC NeutronRemoveRouterInterface/v2 --cli-profile=profileName --router_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  port_id
    string    路由器添加的端口对应的ID
  subnet_id
    string    路由器添加的子网对应的ID
  tenant_id
    string    项目ID
  project_id
    string    项目ID
  id
    string    路由器的ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "b625c58c-0cfe-49e0-acc8-f2374f8187ff",
  "port_id": "34d7d063-8f40-4958-b420-096db40d4067",
  "project_id": "6fbe9263116a4b68818cf1edce16bc4f",
  "subnet_id": "4b910a10-0860-428b-b463-d84dbc5e288e",
  "tenant_id": "3d72597871904daeb6887f75f848b531"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
