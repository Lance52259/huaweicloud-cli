# ListEcnAccessPointByEcnId

根据企业连接网络ID，查询其下所有接入点

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/enterprise-connect-network/{{ecn_id}}/access-point`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户账号ID
  --ecn_id
    required    string    path    企业连接网络ID
```

## 请求示例

```bash
hcloud EC ListEcnAccessPointByEcnId --cli-profile=profileName --domain_id=value --ecn_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_points
    array    -
  access_points.attach_vpc_count
    integer    关联VPC数量
  access_points.bandwidth_size
    integer    带宽
  access_points.bind_ieg_count
    integer    绑定智能企业网关数量
  access_points.created_at
    string    创建时间
  access_points.id
    string    企业连接网络接入点ID
  access_points.region_id
    string    区域ID
  access_points.updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_points": [
    {
      "attach_vpc_count": 1,
      "bandwidth_size": 10,
      "bind_ieg_count": 1,
      "created_at": "2023-05-05T06:19:49.289Z",
      "id": "cb4a631d-2e3f-4e33-88f6-ca3fa348c36c",
      "region_id": "cn-north-4",
      "updated_at": "2023-05-05T06:19:49.289Z"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
