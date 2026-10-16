# ShowInternetBandwidth

查询全域公网带宽详情

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/internet-bandwidths/{{internet_bandwidth_id}}`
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
  --internet_bandwidth_id
    required    string    path    -
  --fields.[N]
    optional    array<string>    query    -
```

## 请求示例

1. 执行 `hcloud GEIP ShowInternetBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ShowInternetBandwidth --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value",
    "internet_bandwidth_id": "value"
  },
  "query": {
    "fields.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud GEIP ShowInternetBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "internet_bandwidth": {
    "access_site": "cn-south-odin",
    "charge_mode": "bandwidth",
    "created_at": "2023-06-29T08:25:12Z",
    "description": null,
    "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
    "enterprise_project_id": 0,
    "freezen_info": null,
    "id": "0a058187-dfb3-46e4-93da-6e7debfe0ff9",
    "ingress_size": 10,
    "is_pre_paid": false,
    "isp": "BGP",
    "name": "bandwidth-8dd3",
    "ratio_95peak": 0,
    "size": 1,
    "status": "normal",
    "tags": [],
    "type": "standard",
    "updated_at": "2023-06-29T08:25:12Z"
  },
  "request_id": "922678354c54227821aa948259a16211"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
