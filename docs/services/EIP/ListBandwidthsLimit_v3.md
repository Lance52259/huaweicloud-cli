# ListBandwidthsLimit

获取EIP带宽限制列表

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/eip/eip-bandwidth-limits`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --charge_mode
    optional    string    query    根据charge_mode过滤
  --fields
    optional    array<string>    query    只显示指定的字段。使用ext-fields时在默认显示的字段基础上追加字段
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
```

## 请求示例

1. 执行 `hcloud EIP ListBandwidthsLimit/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP ListBandwidthsLimit/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "charge_mode": "value",
    "fields": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "page_reverse": true
  }
}
```

```bash
hcloud EIP ListBandwidthsLimit/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  eip_bandwidth_limits.[N].id
    string    - 功能说明：弹性公网IP的唯一标识
  eip_bandwidth_limits.[N].charge_mode
    string    带宽的计费模式
  eip_bandwidth_limits.[N].min_size
    integer    该类型带宽可购买的最小size
  eip_bandwidth_limits.[N].max_size
    integer    该类型带宽可购买的最大size
  eip_bandwidth_limits.[N].ext_limit.min_ingress_size
    integer    - 最小入云限速
  eip_bandwidth_limits.[N].ext_limit.max_ingress_size
    integer    - 最大入云限速
  eip_bandwidth_limits.[N].ext_limit.ratio_95peak
    integer    95计费保底率
  page_info.previous_marker
    string    翻页时，作为前一页的marker取值
  page_info.next_marker
    string    翻页时，作为后一页的marker取值
  page_info.current_count
    integer    当前页的数据总数
  request_id
    string    本次请求编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "eip_bandwidth_limits": [
    {
      "charge_mode": "bandwidth",
      "ext_limit": null,
      "id": "08b4700e-cc3c-4aed-a35a-66022bcbd0f6",
      "max_size": 500,
      "min_size": 1
    },
    {
      "charge_mode": "traffic",
      "ext_limit": null,
      "id": "8a6990e6-638c-4a80-9da7-3c1a465ccf59",
      "max_size": 2000,
      "min_size": 5
    }
  ],
  "page_info": [
    {
      "current_count": 2,
      "previous_marker": "08b4700e-cc3c-4aed-a35a-66022bcbd0f6"
    }
  ],
  "request_id": "4e5945ddd409f306b3cb4fd921a45390"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
