# ListAccessSites

查询接入点列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/access-sites`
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
  --fields.[N]
    optional    array<string>    query    -
  --id.[N]
    optional    array<string>    query    -
  --iec_az_code.[N]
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
  --proxy_region.[N]
    optional    array<string>    query    -
  --sort_dir.[N]
    optional    array<string>    query    排序的方向，倒序或者正序
  --sort_key.[N]
    optional    array<string>    query    按照sort_key指定的字段排序
```

## 请求示例

1. 执行 `hcloud GEIP ListAccessSites --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListAccessSites --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "fields.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "iec_az_code.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "offset": 1,
    "page_reverse": true,
    "proxy_region.[N]": [
      "value1"
    ],
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud GEIP ListAccessSites --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_sites": [
    {
      "cn_name": "贵安奥丁一",
      "created_at": "2023-03-30T07:08:52Z",
      "en_name": "CN-South-Odin",
      "id": "1529948f-b902-4669-a7f7-15892d64e162",
      "iec_az_code": null,
      "name": "cn-south-odin",
      "proxy_region": "cn-southwest-242",
      "updated_at": "2023-05-09T06:36:50Z"
    },
    {
      "cn_name": "test",
      "created_at": "2023-08-18T08:24:41Z",
      "en_name": "test",
      "id": "2d6ffa48-3904-4b40-8602-9fc943994a4e",
      "iec_az_code": "dddddadasd",
      "name": "cn-south-test",
      "proxy_region": "cn-southwest-242",
      "updated_at": "2023-08-18T08:59:10Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "1529948f-b902-4669-a7f7-15892d64e162"
  },
  "request_id": "d224afc0e7add65c715707dbadd3004a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
