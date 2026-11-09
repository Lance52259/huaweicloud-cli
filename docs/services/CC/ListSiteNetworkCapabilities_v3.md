# ListSiteNetworkCapabilities

查询分支网络的能力列表。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/dcaas/site-network/capabilities`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --specification
    optional    array    query    根据分支网络租户能力名查询，可查询多个类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC ListSiteNetworkCapabilities/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListSiteNetworkCapabilities/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "specification": [
      "site-network.is-support"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC ListSiteNetworkCapabilities/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  page_info.next_marker
    string    向后分页标识符。
  page_info.previous_marker
    string    向前分页标识符。
  page_info.current_count
    integer    当前列表中资源数量。
  capabilities.[N]
    array<string>    分支网络租户能力详情条目。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "capabilities": [
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "1b7de9bb-e222-45b0-a3c2-65210349e578",
      "is_support": true,
      "specification": "site-network.is-support"
    },
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "bd231847-18a6-4ae3-adc0-0b0c1d706634",
      "is_support_enterprise_project": true,
      "specification": "site-network.is-support-enterprise-project"
    },
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "af56b862-ad14-4b8b-8919-1eef0bc08913",
      "is_support_tag": true,
      "specification": "site-network.is-support-tag"
    },
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "d4ed18c8-8ec8-4022-98b7-8fbb5ca487a5",
      "is_support_intra_region": false,
      "specification": "site-network.is-support-intra-region"
    },
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "de73beea-9104-43e6-888e-2513883091af",
      "specification": "site-network.support-topologies",
      "support_topologies": [
        "P2P"
      ]
    },
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "892a448c-62bd-46c9-aca0-44f1a7bb3eda",
      "specification": "site-network.support-regions",
      "support_regions": [
        "region-abc",
        "region-def"
      ]
    },
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "8f6adfa5-517a-4a52-b04e-6b2e90836b01",
      "specification": "site-network.support-locations",
      "support_locations": [
        "接入点"
      ]
    },
    {
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "57b48e0b-16c7-4f32-9092-81e0816d7e74",
      "size_range": {
        "max": 100,
        "min": 10
      },
      "specification": "site-connection-bandwidth.size-range"
    },
    {
      "charge_mode": [
        "bwd"
      ],
      "domain_id": "77c0f00509d542629d032230098950c7",
      "id": "fc04670b-d8c9-4551-b128-ef65693ec3ef",
      "specification": "site-connection-bandwidth.charge-mode"
    }
  ],
  "page_info": {
    "current_count": 9
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
