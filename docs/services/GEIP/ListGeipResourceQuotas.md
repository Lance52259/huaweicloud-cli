# ListGeipResourceQuotas

查询租户全域弹性公网IP配额

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/quotas`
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
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
  --type.[N]
    optional    array<string>    query    -
```

## 请求示例

1. 执行 `hcloud GEIP ListGeipResourceQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListGeipResourceQuotas --skeleton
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
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "page_reverse": true,
    "type.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud GEIP ListGeipResourceQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "min": 0,
        "quota": 200,
        "type": "geip",
        "used": 3
      },
      {
        "min": 0,
        "quota": 50,
        "type": "geip_segment",
        "used": 1
      },
      {
        "min": 0,
        "quota": 20,
        "type": "internetBandwidth",
        "used": 3
      },
      {
        "min": 0,
        "quota": 5,
        "type": "internetBandwidthIP",
        "used": 1
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
