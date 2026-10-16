# AddEcnWithEr

关联企业路由器到企业连接网络

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/enterprise-connect/enterprise-connect-network/{{ecn_id}}/relationship/enterprise-router`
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
  --er_id
    required    string    body    企业路由器ID
  --region_id
    required    string    body    区域ID
  --region_project_id
    required    string    body    企业路由器区域项目ID
```

## 请求示例

1. 执行 `hcloud EC AddEcnWithEr --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC AddEcnWithEr --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "er_id": "value",
    "region_id": "value",
    "region_project_id": "value"
  },
  "path": {
    "domain_id": "value",
    "ecn_id": "value"
  }
}
```

```bash
hcloud EC AddEcnWithEr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  created_at
    string    创建时间
  er_id
    string    企业路由器ID
  health_status
    string    健康状态
  id
    string    企业连接网络关联企业路由器ID
  region_id
    string    区域ID
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_at": "2021-12-22T09:12:33.001Z",
  "er_id": "cb4a631d-2e3f-4e33-88f6-ca3fa348c36c",
  "health_status": "normal",
  "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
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
