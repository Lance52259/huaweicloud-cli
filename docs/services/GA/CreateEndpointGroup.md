# CreateEndpointGroup

创建终端节点组。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`POST /v1/endpoint-groups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --endpoint_group.listeners.[N].id
    required    string    body    关联监听器ID。
  --endpoint_group.name
    required    string    body    终端节点组名称，取值范围：1~64个字符之间，只能由数字、字母、中划线和中文组成。
  --endpoint_group.region_id
    required    string    body    终端节点组所属区域ID。
  --endpoint_group.description
    optional    string    body    终端节点组描述信息，取值范围：0~255个字符之间，禁止输入字符：<>。
  --endpoint_group.traffic_dial_percentage
    optional    integer    body    流量拨分到此组的百分比。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GA CreateEndpointGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA CreateEndpointGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "endpoint_group": {
      "description": "endpoint-group description",
      "listeners": [
        {
          "id": "1b421c2d-7e78-4a78-9ee4-c8ccba41f15b"
        }
      ],
      "name": "endpoint-group1",
      "region_id": "ap-southeast-1",
      "traffic_dial_percentage": 10
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GA CreateEndpointGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  endpoint_group.id
    string    终端节点组ID。
  endpoint_group.name
    string    终端节点组名称，取值范围：1~64个字符之间，只能由数字、字母、中划线和中文组成。
  endpoint_group.description
    string    终端节点组描述信息，取值范围：0~255个字符之间，禁止输入字符：<>。
  endpoint_group.status
    string    配置状态，取值：
    - ACTIVE：运行中
    - PENDING：待定
    - ERROR：错误
    - DELETING：正在删除
  endpoint_group.traffic_dial_percentage
    integer    流量拨分到此组的百分比。
  endpoint_group.region_id
    string    终端节点组所属区域ID。
  endpoint_group.listeners.[N].id
    string    关联监听器ID。
  endpoint_group.created_at
    string    创建时间。
  endpoint_group.updated_at
    string    更新时间。
  endpoint_group.domain_id
    string    租户ID。
  endpoint_group.frozen_info.status
    integer    云服务或资源实例状态，取值：
    - 0：解冻/正常（云服务恢复正常）。
    - 1：冻结（资源和数据会保留，但租户无法再正常使用云服务）。
    - 2：删除/终止（资源和数据将清除）。
  endpoint_group.frozen_info.effect
    integer    在冻结/解冻操作下，取值：
    - 1（默认值）：冻结可释放。
    - 2：冻结不可释放。
    - 3：冻结后不可续费。
  endpoint_group.frozen_info.scene.[N]
    array<string>    更新云服务状态的业务场景，取值：
    - ARREAR（默认值）：欠费场景。为正常的运营业务场景，包括包周期资源到期、按需资源扣费失败。
    - POLICE：公安冻结场景。
    - ILLEGAL：违规冻结场景。
    - VERIFY：客户未实名认证冻结场景。
    - PARTNER：合作伙伴冻结（合作伙伴冻结子客户资源）。
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "endpoint_group": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "endpoint-group description",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "frozen_info": {
      "effect": 1,
      "scene": [
        "ARREAR",
        "POLICE"
      ],
      "status": 2
    },
    "id": "3a9f50bb-f041-4eac-a117-82472d8a0007",
    "listeners": [
      {
        "id": "1b11747a-b139-492f-9692-2df0b1c87193"
      }
    ],
    "name": "endpoint-group-name",
    "region_id": "ap-southeast-1",
    "status": "ACTIVE",
    "traffic_dial_percentage": 10,
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
