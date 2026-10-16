# UpdateNetworkInstance

更新网络实例。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{domain_id}}/ccaas/network-instances/{{id}}`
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
  --network_instance.cidrs.[N]
    optional    array<string>    body    网络实例发布的网段路由列表。
  --network_instance.description
    optional    string    body    实例描述。不支持 <>。
  --network_instance.name
    optional    string    body    实例名称。
```

## 请求示例

1. 执行 `hcloud CC UpdateNetworkInstance/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC UpdateNetworkInstance/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "network_instance": {
      "cidrs": [
        {}
      ],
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
hcloud CC UpdateNetworkInstance/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "network_instance": {
    "cidrs": [
      "192.168.1.0/24"
    ],
    "cloud_connection_id": "XXX",
    "created_at": "2023-09-20T09:33:15Z",
    "description": "new description",
    "domain_id": "XXX",
    "id": "XXX",
    "instance_domain_id": "",
    "instance_id": "0a6904ae-04d2-42ff-91d5-7d421c60a04c",
    "name": "",
    "project_id": "XXX",
    "region_id": "region-abc",
    "status": "ACTIVE",
    "type": "vpc",
    "updated_at": "2023-09-21T03:28:08Z"
  },
  "request_id": "1e3cd137d7c27ad139886f23ade736b0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
