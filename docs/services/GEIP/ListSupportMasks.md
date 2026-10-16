# ListSupportMasks

查询全域弹性公网IP段支持的掩码列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/global-eip-segments/support-masks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    -
  --fields.[N]
    optional    array<string>    query    -
  --id.[N]
    optional    array<string>    query    -
  --ip_version.[N]
    optional    array<integer>    query    -
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --mask
    optional    integer    query    -
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
  --sort_dir.[N]
    optional    array<string>    query    排序的方向，倒序或者正序
  --sort_key.[N]
    optional    array<string>    query    按照sort_key指定的字段排序
```

## 请求示例

1. 执行 `hcloud GEIP ListSupportMasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListSupportMasks --skeleton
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
    "ip_version.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "mask": 1,
    "offset": 1,
    "page_reverse": true,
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
hcloud GEIP ListSupportMasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "previous_marker": "13d076eb-925f-49d5-a95a-8cbb4a27b736"
  },
  "request_id": "d224afc0e7add65c715707dbadd3004a",
  "support_masks": [
    {
      "created_at": "2023-08-08T02:01:28Z",
      "id": "13d076eb-925f-49d5-a95a-8cbb4a27b736",
      "ip_version": 4,
      "mask": 26,
      "updated_at": "2023-08-08T02:01:28Z"
    },
    {
      "created_at": "2023-08-10T03:31:30Z",
      "id": "816b91a8-076e-4a21-b3b7-473cda4c77e9",
      "ip_version": 6,
      "mask": 126,
      "updated_at": "2023-08-10T03:31:30Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
