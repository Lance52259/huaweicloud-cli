# ListInternetBandwidths

查询全域公网带宽列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/internet-bandwidths`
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
  --access_site.[N]
    optional    array<string>    query    -
  --enterprise_project_id.[N]
    optional    array<string>    query    -
  --ext-fields.[N]
    optional    array<string>    query    -
  --fields.[N]
    optional    array<string>    query    -
  --id.[N]
    optional    array<string>    query    -
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --name.[N]
    optional    array<string>    query    -
  --name_like
    optional    string    query    -
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
  --size.[N]
    optional    array<integer>    query    -
  --sort_dir.[N]
    optional    array<string>    query    排序的方向，倒序或者正序
  --sort_key.[N]
    optional    array<string>    query    按照sort_key指定的字段排序
  --status.[N]
    optional    array<string>    query    -
  --tags.[N]
    optional    array<string>    query    -
  --type.[N]
    optional    array<string>    query    -
```

## 请求示例

1. 执行 `hcloud GEIP ListInternetBandwidths --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListInternetBandwidths --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "access_site.[N]": [
      "value1"
    ],
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "ext-fields.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "name_like": "value",
    "offset": 1,
    "page_reverse": true,
    "size.[N]": [
      "value1"
    ],
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ],
    "status.[N]": [
      "value1"
    ],
    "tags.[N]": [
      "value1"
    ],
    "type.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud GEIP ListInternetBandwidths --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "internet_bandwidths": [
    {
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
    {
      "access_site": "cn-south-odin",
      "charge_mode": "bandwidth",
      "created_at": "2023-06-09T06:54:35Z",
      "description": null,
      "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
      "enterprise_project_id": 0,
      "freezen_info": null,
      "id": "0c5dcd3e-8871-44c3-8619-31a6aa162f7f",
      "ingress_size": 10,
      "is_pre_paid": false,
      "isp": "BGP",
      "name": "bandwidth-b5be",
      "ratio_95peak": 0,
      "size": 5,
      "status": "normal",
      "tags": [],
      "type": "standard",
      "updated_at": "2023-06-09T06:54:35Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "0a058187-dfb3-46e4-93da-6e7debfe0ff9"
  },
  "request_id": "d224afc0e7add65c715707dbadd3004a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
