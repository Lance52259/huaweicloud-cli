# ListAgreements

查询合约

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/dcaas/agreement`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    domain_id
  --agreement_id.[N]
    optional    array<string>    query    合约id
  --agreement_status.[N]
    optional    array<string>    query    合约状态
  --agreement_type.[N]
    optional    array<string>    query    合约类型
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    上一页最后一条资源记录的ID，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --offset
    optional    integer    query    分页偏移量
  --page_reverse
    optional    boolean    query    分页参数
  --sort_dir.[N]
    optional    array<string>    query    返回结果按照升序(asc)或降序(desc)排列，默认为asc
  --sort_key.[N]
    optional    array<string>    query    排序字段:
    - agreement_id: 合约ID
    - agreement_type: 合约类型
    - agreement_status: 合约状态
```

## 请求示例

1. 执行 `hcloud DC ListAgreements --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListAgreements --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "agreement_id.[N]": [
      "value1"
    ],
    "agreement_status.[N]": [
      "value1"
    ],
    "agreement_type.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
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
hcloud DC ListAgreements --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agreements
    array    -
  agreements.agreement_id
    string    合约id
  agreements.agreement_status
    string    -
  agreements.agreement_type
    string    -
  agreements.domain_id
    string    domain id
  agreements.signed_time
    string    签约时间
  agreements.url
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agreements": [
    {
      "agreement_id": "string",
      "agreement_status": "SIGNED",
      "agreement_type": "DC_OUT_TRAFFIC_FEE_CONFIRM",
      "domain_id": "string",
      "signed_time": "string",
      "url": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
