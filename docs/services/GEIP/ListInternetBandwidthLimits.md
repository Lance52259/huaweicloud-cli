# ListInternetBandwidthLimits

查询全域公网带宽限制列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/internet-bandwidth-limits`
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
  --charge_mode.[N]
    optional    array<string>    query    -
  --fields.[N]
    optional    array<string>    query    -
  --sort_dir.[N]
    optional    array<string>    query    排序的方向，倒序或者正序
  --sort_key.[N]
    optional    array<string>    query    按照sort_key指定的字段排序
  --type
    optional    string    query    -
```

## 请求示例

1. 执行 `hcloud GEIP ListInternetBandwidthLimits --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListInternetBandwidthLimits --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "charge_mode.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ],
    "type": "value"
  }
}
```

```bash
hcloud GEIP ListInternetBandwidthLimits --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "internet_bandwidth_limits": [
    {
      "charge_mode": "95peak_guar",
      "ext_limit": {
        "max_ingress_size": 2000,
        "min_ingress_size": 100,
        "ratio_95peak": 0
      },
      "id": "97320d4e-d260-4191-a033-59897cd58e4d",
      "max_size": 2000,
      "min_size": 100,
      "type": "standard"
    },
    {
      "charge_mode": "traffic",
      "ext_limit": null,
      "id": "e22cf02e-882d-41ec-8816-60e550ca4233",
      "max_size": 2000,
      "min_size": 1,
      "type": "standard"
    },
    {
      "charge_mode": "bandwidth",
      "ext_limit": null,
      "id": "6f5283ce-c6c5-4d1b-b627-1d4555231a70",
      "max_size": 2000,
      "min_size": 1,
      "type": "ccc"
    }
  ],
  "request_id": "d224afc0e7add65c715707dbadd3004a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
