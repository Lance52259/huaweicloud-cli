# CreateEndpointGroup

创建终端节点组。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`POST /v1/endpoint-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud GA CreateEndpointGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA CreateEndpointGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "endpoint_group": {
      "description": "value",
      "listeners": [
        {
          "id": "value"
        }
      ],
      "name": "value",
      "region_id": "value",
      "traffic_dial_percentage": 1
    }
  }
}
```

```bash
hcloud GA CreateEndpointGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
