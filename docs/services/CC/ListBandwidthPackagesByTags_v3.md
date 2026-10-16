# ListBandwidthPackagesByTags

通过标签过滤带宽包实例。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/bandwidth-packages/filter`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --tags.[N].key
    required    string    body    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --tags.[N].values.[N]
    required    array<string>    body    相同键的值列表
```

## 请求示例

1. 执行 `hcloud CC ListBandwidthPackagesByTags/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListBandwidthPackagesByTags/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CC ListBandwidthPackagesByTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidth_packages": [
    {
      "admin_state_up": true,
      "bandwidth": 5,
      "billing_mode": "3",
      "charge_mode": "bandwidth",
      "created_at": "2023-09-20T08:37:15Z",
      "description": "",
      "domain_id": "XXX",
      "enterprise_project_id": "0",
      "id": "XXXXX",
      "interflow_mode": "Area",
      "local_area_id": "Chinese-Mainland",
      "name": "test_bwp_name",
      "order_id": "",
      "product_id": "",
      "project_id": "XXX",
      "remote_area_id": "Chinese-Mainland",
      "resource_id": "",
      "resource_type": "",
      "spec_code": "bandwidth.cmtocm",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value2"
        }
      ],
      "updated_at": "2023-09-20T08:37:15Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "XXX",
    "previous_marker": "XXX"
  },
  "request_id": "61126320a1802d5c6444f9d2d76526c2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
