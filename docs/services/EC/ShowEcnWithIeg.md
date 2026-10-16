# ShowEcnWithIeg

查询企业连接网络与单个智能企业网关绑定关系

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/enterprise-connect/enterprise-connect-network/{{ecn_id}}/relationship/intelligent-enterprise-gateway/{{relation_id}}`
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
  --relation_id
    required    string    path    企业连接网络绑定关系ID
```

## 请求示例

```bash
hcloud EC ShowEcnWithIeg --cli-profile=profileName --domain_id=value --ecn_id=value --relation_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  created_at
    string    创建时间
  health_status
    string    健康状态
  id
    string    企业连接网络绑定智能企业网关ID
  ieg_id
    string    智能企业网关ID
  region_id
    string    区域ID
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2021-12-22T09:12:33.001Z",
  "health_status": "normal",
  "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "ieg_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "region_id": "cn-north-4",
  "status": "binding"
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
