# UpdateCloudConnection

更新云连接实例。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{domain_id}}/ccaas/cloud-connections/{{id}}`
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
  --cloud_connection.description
    optional    string    body    实例描述。不支持 <>。
  --cloud_connection.name
    optional    string    body    实例名称。
```

## 请求示例

1. 执行 `hcloud CC UpdateCloudConnection/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC UpdateCloudConnection/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_connection": {
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "domain_id": "value",
    "id": "value"
  }
}
```

```bash
hcloud CC UpdateCloudConnection/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cloud_connection": {
    "admin_state_up": true,
    "bandwidth_package_number": 0,
    "created_at": "2023-09-20T08:28:28Z",
    "description": "new cloud-connection description",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "XXX",
    "inter_region_bandwidth_number": 0,
    "name": "new cloud-connection name",
    "network_instance_number": 0,
    "status": "ACTIVE",
    "tags": [],
    "updated_at": "2023-09-20T09:24:38Z",
    "used_scene": "vpc"
  },
  "request_id": "0e44ca4e6c250521d154e96a7e2b3cf0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
