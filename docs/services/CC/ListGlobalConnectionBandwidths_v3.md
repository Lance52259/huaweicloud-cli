# ListGlobalConnectionBandwidths

查询全域互联带宽列表。
分页查询使用的参数为marker、limit。marker和limit一起使用时才会生效，单独使用无效。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/gcb/gcbandwidths`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --admin_state
    optional    array    query    根据带宽状态过滤全域互联带宽列表：
    - NORMAL: 正常
    - FREEZED: 冻结
  --binding_service
    optional    array    query    根据支持绑定实例类型过滤全域互联带宽列表。实例类型：
    - CC: 云连接
    - GEIP: 全域弹性公网IP
    - GCN: 中心网络
    - GSN: 分支网络
  --charge_mode
    optional    array    query    根据计费方式过滤全域互联带宽列表：
    - bwd: 按带宽计费
    - '95': 按传统型95计费
    - 95avr (日95计费)
  --enterprise_project_id
    optional    array    query    根据企业项目ID过滤列表。
  --id
    optional    array    query    根据ID查询，可查询多个ID。
  --instance_id
    optional    array    query    根据绑定实例id过滤全域互联带宽列表。
  --instance_type
    optional    array    query    根据绑定实例类型过滤全域互联带宽列表。实例类型：
    - CC: 云连接
    - GEIP: 全域弹性公网IP
    - GCN: 中心网络
    - GSN: 分支网络
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --name
    optional    array    query    根据名称查询，可查询多个名称。
  --type
    optional    array    query    根据带宽类型过滤全域互联带宽列表。带宽类型：
    - TrsArea: 跨区带宽
    - Area: 大区带宽
    - SubArea: 区域带宽
    - Region: 城域带宽
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC ListGlobalConnectionBandwidths/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListGlobalConnectionBandwidths/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "admin_state": [
      "value1"
    ],
    "binding_service": [
      "value1"
    ],
    "charge_mode": [
      "value1"
    ],
    "enterprise_project_id": [
      "cb2c2ae5-cbda-476b-8243-01c09973552f"
    ],
    "id": [
      "b30ce6ac-bc8f-02d3-6b43-175b950b0fc3"
    ],
    "instance_id": [
      "value1"
    ],
    "instance_type": [
      "value1"
    ],
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "name": [
      "name"
    ],
    "type": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC ListGlobalConnectionBandwidths/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  globalconnection_bandwidths.[N]
    array<string>    全域互联带宽实例的详细信息。
```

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
