# ListGeipPools

查询全域弹性公网IP池列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/geip-pools`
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
  --fields.[N]
    optional    array<string>    query    -
  --id.[N]
    optional    array<string>    query    -
  --ip_version.[N]
    optional    array<string>    query    -
  --isp.[N]
    optional    array<string>    query    -
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --name.[N]
    optional    array<string>    query    -
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
  --sort_dir.[N]
    optional    array<string>    query    排序的方向，倒序或者正序
  --sort_key.[N]
    optional    array<string>    query    按照sort_key指定的字段排序
  --status.[N]
    optional    array<string>    query    -
  --type.[N]
    optional    array<string>    query    -
```

## 请求示例

1. 执行 `hcloud GEIP ListGeipPools --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListGeipPools --skeleton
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
    "fields.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "ip_version.[N]": [
      "value1"
    ],
    "isp.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "offset": 1,
    "page_reverse": true,
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ],
    "status.[N]": [
      "value1"
    ],
    "type.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud GEIP ListGeipPools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "geip_pools": [
    {
      "access_site": "cn-south-odin",
      "allowed_bandwidth_types": [
        {
          "cn_name": "标准带宽",
          "en_name": "Standard",
          "type": "standard"
        }
      ],
      "cn_name": "GEIP段页面调试IPv6池",
      "created_at": "2023-08-08T02:50:33Z",
      "en_name": "segment-v6-for-ui",
      "id": "01c2a3b2-2530-419d-88f0-b3d5e3d8f082",
      "ip_version": 6,
      "isp": "BGP",
      "name": "segment-v6-for-ui",
      "type": "GEIP_SEGMENT",
      "updated_at": "2023-08-23T10:13:30Z"
    },
    {
      "access_site": "cn-south-odin",
      "allowed_bandwidth_types": [
        {
          "cn_name": "标准带宽",
          "en_name": "Standard",
          "type": "standard"
        }
      ],
      "cn_name": "奥丁测试池",
      "created_at": "2023-04-06T03:40:46Z",
      "en_name": "cn-south-odin",
      "id": "76612916-63a0-4606-b91c-b0230f079f40",
      "ip_version": 4,
      "isp": "BGP",
      "name": "cn-south-odin",
      "type": "GEIP",
      "updated_at": "2023-12-11T14:56:10Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "01c2a3b2-2530-419d-88f0-b3d5e3d8f082"
  },
  "request_id": "d224afc0e7add65c715707dbadd3004a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
