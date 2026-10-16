# ListVirsubnetCidrReservations

当您的子网预留网段创建成功后，您可以通过调用该接口查询所有子网预留网段信息，包括子网预留网段名称、IP网段等。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/virsubnet-cidr-reservations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cidr
    optional    array<string>    query    **参数解释**：
    子网预留网段的IP网段。可以使用该字段过滤子网预留网段，支持传入多个IP网段过滤。
    **取值范围**：
    不涉及。
  --description
    optional    array<string>    query    **参数解释**：
    子网预留网段的描述信息。可以使用该字段过滤子网预留网段，支持传入多个描述信息进行过滤。
    **取值范围**：
    不涉及。
  --enterprise_project_id
    optional    string    query    **参数解释**：
    子网预留网段所属的企业项目ID。可以使用该字段过滤某个企业项目下的子网预留网段。
    **取值范围**：
    - 最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
    - 若需要查询当前用户所有有权限查看企业项目绑定的子网预留网段，请传参all_granted_eps。
  --id
    optional    array<string>    query    **参数解释**：
    子网预留网段的资源ID。可以使用该字段过滤子网预留网段，支持传入多个ID过滤。
    **取值范围**：
    不涉及。
  --ip_version
    optional    array<integer>    query    **参数解释**：
    子网预留网段所在子网的IP版本。可以使用该字段过滤子网预留网段，支持传入多个IP版本过滤。
    **取值范围**：
    - 4：过滤出IPv4子网预留网段。
    - 6：过滤出IPv6子网预留网段。
  --limit
    optional    integer    query    **参数解释**：
    每页返回的资源个数。
    **取值范围**：
    0~2000
  --marker
    optional    string    query    **参数解释**：
    分页查询起始的资源ID，为空时查询第一页。
    **取值范围**：
    子网预留网段的资源ID。
  --name
    optional    array<string>    query    **参数解释**：
    子网预留网段的名称。可以使用该字段过滤满足条件的子网预留网段，支持传入多个名称过滤。
    **取值范围**：
    不涉及。
  --virsubnet_id
    optional    array<string>    query    **参数解释**：
    子网预留网段所在的子网ID。可以使用该字段过滤子网预留网段，支持传入多个ID过滤。
    **取值范围**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud VPC ListVirsubnetCidrReservations/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListVirsubnetCidrReservations/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cidr": [
      "value1"
    ],
    "description": [
      "value1"
    ],
    "enterprise_project_id": "value",
    "id": [
      "value1"
    ],
    "ip_version": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "virsubnet_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud VPC ListVirsubnetCidrReservations/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  virsubnet_cidr_reservations.[N].id
    string    **参数解释**：
    子网预留网段的资源ID。子网预留网段创建成功后，会生成一个子网预留网段 ID，是子网预留网段对应的唯一标识。
    **取值范围**：
    带“-”的标准UUID格式。
  virsubnet_cidr_reservations.[N].virsubnet_id
    string    **参数解释**：
    子网预留网段所在子网的ID。
    **取值范围**：
    带“-”的标准UUID格式。
  virsubnet_cidr_reservations.[N].vpc_id
    string    **参数解释**：
    子网预留网段所在VPC的ID。
    **取值范围**：
    带“-”的标准UUID格式。
  virsubnet_cidr_reservations.[N].ip_version
    integer    **参数解释**：
    子网预留网段的IP版本。
    **取值范围**：
    - 4：IPv4
    - 6：IPv6
  virsubnet_cidr_reservations.[N].cidr
    string    **参数解释**：
    子网预留网段的IP网段。
    **取值范围**：
    CIDR格式，掩码长度最小值为“所属子网的网段掩码 + 2”，最大值为32（IPv4）或128（IPv6）。
  virsubnet_cidr_reservations.[N].name
    string    **参数解释**：
    子网预留网段的名称。
    **取值范围**：
    1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）。
  virsubnet_cidr_reservations.[N].description
    string    **参数解释**：
    子网预留网段的描述信息。
    **取值范围**：
    0-255个字符，不能包含“<”和“>”。
  virsubnet_cidr_reservations.[N].project_id
    string    **参数解释**：
    子网预留网段所属的项目ID。
    **取值范围**：
    不涉及。
  virsubnet_cidr_reservations.[N].created_at
    string    **参数解释**：
    子网预留网段的创建时间。
    **取值范围**：
    UTC时间格式，yyyy-MM-ddTHH:mm:ssZ。
  virsubnet_cidr_reservations.[N].updated_at
    string    **参数解释**：
    子网预留网段最近一次更新的时间。
    **取值范围**：
    UTC时间格式，yyyy-MM-ddTHH:mm:ssZ。
  request_id
    string    **参数解释**：
    请求ID。
    **取值范围**：
    不涉及。
  page_info.previous_marker
    string    当前页第一条记录
  page_info.current_count
    integer    当前页总数
  page_info.next_marker
    string    当前页最后一条记录，最后一页时无next_marker字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"virsubnet_cidr_reservations\": [\n        {\n            \"id\": \"987d7959-9c48-ad49-2fdd-bf4146d6ebc4\",\n            \"virsubnet_id\": \"fb0e2bd6-190f-0d1a-7728-a5f6b1d8dd19\",\n            \"vpc_id\": \"cef5d621-6c20-d5df-74e8-746271fba734\",\n            \"ip_version\": 4,\n            \"cidr\": \"192.168.21.96/28\",\n            \"name\": \"test\",\n            \"description\": \"for test\",\n            \"project_id\": \"11e8dd119c77479db890e266e68c1ecf\",\n            \"created_at\": \"2024-09-09T10:20:35Z\",\n            \"updated_at\": \"2024-09-09T10:20:35Z\",\n        },\n        {\n            \"id\": \"ed4edb94-754c-7848-bb77-2d381906c535\",\n            \"virsubnet_id\": \"fb0e2bd6-190f-0d1a-7728-a5f6b1d8dd19\",\n            \"vpc_id\": \"cef5d621-6c20-d5df-74e8-746271fba734\",\n            \"ip_version\": 4,\n            \"cidr\": \"192.168.21.128/27\",\n            \"name\": \"test2\",\n            \"description\": \"for test\",\n            \"project_id\": \"11e8dd119c77479db890e266e68c1ecf\",\n            \"created_at\": \"2024-09-09T11:56:27Z\",\n            \"updated_at\": \"2024-09-09T11:56:27Z\",\n        }\n    ],\n    \"page_info\": {\n        \"previous_marker\": \"987d7959-9c48-ad49-2fdd-bf4146d6ebc4\",\n        \"current_count\": 2\n    },\n    \"request_id\": \"5cd6bbc22313ccb6933540d6f9302d81\"\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
