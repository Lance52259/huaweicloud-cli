# ListGlobalConnectionBandwidths

查询全域互联带宽列表。
分页查询使用的参数为marker、limit。marker和limit一起使用时才会生效，单独使用无效。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/gcb/gcbandwidths`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --admin_state.[N]
    optional    array<string>    query    根据带宽状态过滤全域互联带宽列表：
    - NORMAL: 正常
    - FREEZED: 冻结
  --binding_service.[N]
    optional    array<string>    query    根据支持绑定实例类型过滤全域互联带宽列表。实例类型：
    - CC: 云连接
    - GEIP: 全域弹性公网IP
    - GCN: 中心网络
    - GSN: 分支网络
  --charge_mode.[N]
    optional    array<string>    query    根据计费方式过滤全域互联带宽列表：
    - bwd: 按带宽计费
    - '95': 按传统型95计费
    - 95avr (日95计费)
  --enterprise_project_id.[N]
    optional    array<string>    query    根据企业项目ID过滤列表。
  --id.[N]
    optional    array<string>    query    根据ID查询，可查询多个ID。
  --instance_id.[N]
    optional    array<string>    query    根据绑定实例id过滤全域互联带宽列表。
  --instance_type.[N]
    optional    array<string>    query    根据绑定实例类型过滤全域互联带宽列表。实例类型：
    - CC: 云连接
    - GEIP: 全域弹性公网IP
    - GCN: 中心网络
    - GSN: 分支网络
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --name.[N]
    optional    array<string>    query    根据名称查询，可查询多个名称。
  --type.[N]
    optional    array<string>    query    根据带宽类型过滤全域互联带宽列表。带宽类型：
    - TrsArea: 跨区带宽
    - Area: 大区带宽
    - SubArea: 区域带宽
    - Region: 城域带宽
```

## 请求示例

1. 执行 `hcloud CC ListGlobalConnectionBandwidths/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListGlobalConnectionBandwidths/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "admin_state.[N]": [
      "value1"
    ],
    "binding_service.[N]": [
      "value1"
    ],
    "charge_mode.[N]": [
      "value1"
    ],
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "instance_id.[N]": [
      "value1"
    ],
    "instance_type.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "type.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CC ListGlobalConnectionBandwidths/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "globalconnection_bandwidths": [
    {
      "binding_service": "CC",
      "bordercross": false,
      "charge_mode": "bwd",
      "created_at": "2024-01-24T08:26:41.914Z",
      "description": "description",
      "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
      "enable_share": false,
      "enterprise_project_id": "0c478f9e-73a4-4c45-b9bc-b2c3bfc0d4c0",
      "frozen": false,
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "instances": [],
      "local_site_code": "site-abc",
      "name": "name",
      "remote_site_code": "site-def",
      "size": 100,
      "sla_level": "Au",
      "spec_code_id": "",
      "tags": [],
      "type": "Region",
      "updated_at": "2024-01-24T08:26:41.914Z"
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
