# UpdateEcnAccessPoint

根据企业连接网络ID，更新接入点

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/enterprise-connect/enterprise-connect-network/{{ecn_id}}/access-point/{{access_point_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --access_point_id
    required    string    path    企业连接网络接入点ID
  --domain_id
    required    string    path    租户账号ID
  --ecn_id
    required    string    path    企业连接网络ID
  --bandwidth_size
    required    integer    body    带宽
  --region_id
    required    string    body    区域ID
```

## 请求示例

1. 执行 `hcloud EC UpdateEcnAccessPoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC UpdateEcnAccessPoint --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidth_size": 1,
    "region_id": "value"
  },
  "path": {
    "access_point_id": "value",
    "domain_id": "value",
    "ecn_id": "value"
  }
}
```

```bash
hcloud EC UpdateEcnAccessPoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attach_vpc_count
    integer    关联VPC数量
  bandwidth_size
    integer    带宽
  bind_ieg_count
    integer    绑定智能企业网关数量
  created_at
    string    创建时间
  id
    string    企业连接网络接入点ID
  region_id
    string    区域ID
  updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attach_vpc_count": 1,
  "bandwidth_size": 10,
  "bind_ieg_count": 1,
  "created_at": "2023-05-05T06:19:49.289Z",
  "id": "cb4a631d-2e3f-4e33-88f6-ca3fa348c36c",
  "region_id": "cn-north-4",
  "updated_at": "2023-05-05T06:19:49.289Z"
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
