# ListTenantGeipSupportInstances

console通过此接口获取指定pop点的全域弹性公网IP允许绑定的region实例信息

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/global-eips/support-instances/{{access_site}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --access_site
    required    string    path    -
  --domain_id
    required    string    path    -
  --fields.[N]
    optional    array<string>    query    -
```

## 请求示例

1. 执行 `hcloud GEIP ListTenantGeipSupportInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListTenantGeipSupportInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "access_site": "value",
    "domain_id": "value"
  },
  "query": {
    "fields.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud GEIP ListTenantGeipSupportInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "d224afc0e7add65c715707dbadd3004a",
  "support_regions": [
    {
      "access_site": "cn-south-odin",
      "created_at": "2023-04-17T07:41:50Z",
      "id": "0eb4d1ce-c7f1-447d-85a2-dbe9c7c360a8",
      "instance_type": "IPV6-PORT",
      "public_border_group": "center",
      "region_id": "cn-southwest-242",
      "status": "active",
      "updated_at": "2023-07-08T03:22:07Z"
    },
    {
      "access_site": "cn-south-odin",
      "created_at": "2023-04-03T07:56:39Z",
      "id": "108f97b3-ab96-45bc-8c8e-1db586ed3752",
      "instance_type": "ECS",
      "public_border_group": "center",
      "region_id": "cn-southwest-242",
      "status": "active",
      "updated_at": "2023-07-08T03:22:23Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
