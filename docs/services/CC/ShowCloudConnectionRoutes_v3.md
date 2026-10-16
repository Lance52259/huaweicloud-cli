# ShowCloudConnectionRoutes

查询云连接路由条目列表。
分页查询使用的参数为marker、limit。marker和limit一起使用时才会生效，单独使用无效。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/cloud-connection-routes/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud CC ShowCloudConnectionRoutes/v3 --cli-profile=profileName --domain_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cloud_connection_route": {
    "cloud_connection_id": "XXX",
    "destination": "192.168.1.0/24",
    "domain_id": "XXX",
    "id": "XXX",
    "instance_id": "XXX",
    "project_id": "XXX",
    "region_id": "region-abc",
    "type": "vpc"
  },
  "request_id": "844d75196c487081d2a32187ea9d3757"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
