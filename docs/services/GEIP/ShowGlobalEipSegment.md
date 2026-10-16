# ShowGlobalEipSegment

查询全域弹性公网IP段详情

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/global-eip-segments/{{global_eip_segment_id}}`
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
  --global_eip_segment_id
    required    string    path    -
  --fields.[N]
    optional    array<string>    query    -
```

## 请求示例

1. 执行 `hcloud GEIP ShowGlobalEipSegment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ShowGlobalEipSegment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value",
    "global_eip_segment_id": "value"
  },
  "query": {
    "fields.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud GEIP ShowGlobalEipSegment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_eip_segment": {
    "access_site": "cn-south-odin",
    "associate_instance": null,
    "cidr": "215.255.202.192/26",
    "cidr_v6": null,
    "created_at": "2023-12-12T11:41:49Z",
    "description": null,
    "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
    "enterprise_project_id": 0,
    "freezen": false,
    "freezen_info": null,
    "geip_pool_name": "test_dc_segment",
    "id": "cc3da1f6-fa84-4161-98f9-89e2563dff27",
    "internet_bandwidth": {
      "id": "1975a0b2-faee-48f5-a0f3-fe1c5586efec",
      "size": 100
    },
    "ip_version": 4,
    "is_pre_paid": false,
    "isp": "BGP",
    "name": "geip-48bb",
    "status": "idle",
    "tags": [],
    "updated_at": "2023-12-12T11:41:50Z"
  },
  "request_id": "d224afc0e7add65c715707dbadd3004a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
