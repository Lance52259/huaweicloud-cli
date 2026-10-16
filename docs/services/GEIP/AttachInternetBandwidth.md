# AttachInternetBandwidth

绑定全域公网带宽

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/global-eips/{{global_eip_id}}/attach-internet-bandwidth`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    -
  --global_eip_id
    required    string    path    -
  --global_eip.internet_bandwidth_id
    required    string    body    全域公网带宽的ID
  --dry_run
    optional    boolean    body    -
```

## 请求示例

1. 执行 `hcloud GEIP AttachInternetBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP AttachInternetBandwidth --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dry_run": true,
    "global_eip": {
      "internet_bandwidth_id": "value"
    }
  },
  "path": {
    "domain_id": "value",
    "global_eip_id": "value"
  }
}
```

```bash
hcloud GEIP AttachInternetBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_eip": {
    "access_site": "cn-south-odin",
    "associate_instance_info": null,
    "created_at": "2023-12-12T07:53:59Z",
    "description": null,
    "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
    "enterprise_project_id": 0,
    "freezen": false,
    "freezen_info": null,
    "geip_pool_name": "cn-south-odin",
    "global_connection_bandwidth_info": null,
    "id": "dad6a045-c939-456c-92f2-3c41b0750260",
    "internet_bandwidth_info": {
      "id": "d916aba2-eb1f-415f-9463-b72dcbf537f8",
      "size": 50
    },
    "ip_address": "10.83.68.72",
    "ip_version": 4,
    "ipv6_address": null,
    "is_pre_paid": false,
    "isp": "BGP",
    "name": "geip-981s-0002",
    "polluted": false,
    "status": "idle",
    "tags": [],
    "updated_at": "2023-12-12T08:07:01Z"
  },
  "request_id": "2fee4b49a8fb7b93ed419b9ba7433354"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
