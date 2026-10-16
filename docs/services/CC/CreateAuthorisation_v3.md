# CreateAuthorisation

网络实例所属租户授予云连接实例所属租户加载其网络实例的权限。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/authorisations`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --authorisation.cloud_connection_domain_id
    required    string    body    被授权云连接实例所属的账户ID。
  --authorisation.cloud_connection_id
    required    string    body    云连接实例ID。
  --authorisation.instance_id
    required    string    body    网络实例（VPC，VGW）的ID。
  --authorisation.instance_type
    required    string    body    授权网络实例的类型:
    - vpc：虚拟私有云
  --authorisation.project_id
    required    string    body    实例所属项目ID。
  --authorisation.region_id
    required    string    body    RegionID。
  --authorisation.description
    optional    string    body    实例描述。不支持 <>。
  --authorisation.name
    optional    string    body    实例名称。
```

## 请求示例

1. 执行 `hcloud CC CreateAuthorisation/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateAuthorisation/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "authorisation": {
      "cloud_connection_domain_id": "value",
      "cloud_connection_id": "value",
      "description": "value",
      "instance_id": "value",
      "instance_type": "value",
      "name": "value",
      "project_id": "value",
      "region_id": "value"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CC CreateAuthorisation/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "authorisation": {
    "cloud_connection_domain_id": "XXX",
    "cloud_connection_id": "XXX",
    "created_at": "2023-09-20T08:03:51Z",
    "description": "",
    "domain_id": "XXX",
    "id": "XXX",
    "instance_id": "XXX",
    "instance_type": "vpc",
    "is_loaded_by_cloud_connection": false,
    "name": "",
    "project_id": "XXX",
    "region_id": "region_id",
    "status": "authorized",
    "updated_at": "2022-09-20T08:03:51Z"
  },
  "request_id": "6a1865ef10104295db6e3b641284b3ed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
