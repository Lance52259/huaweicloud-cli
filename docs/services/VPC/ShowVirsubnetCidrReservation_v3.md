# ShowVirsubnetCidrReservation

当您的子网预留网段创建成功后，您可以通过调用该接口查询单个子网预留网段的详细信息，包括子网预留网段的名称、IP网段等。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/virsubnet-cidr-reservations/{{virsubnet_cidr_reservation_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --virsubnet_cidr_reservation_id
    required    string    path    **参数解释**：
    子网预留网段的资源ID。
    **取值范围**：
    不涉及。
```

## 请求示例

```bash
hcloud VPC ShowVirsubnetCidrReservation/v3 --cli-profile=profileName --project_id=value --virsubnet_cidr_reservation_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：
    请求ID。
    **取值范围**：
    不涉及。
  virsubnet_cidr_reservation.id
    string    **参数解释**：
    子网预留网段的资源ID。子网预留网段创建成功后，会生成一个子网预留网段 ID，是子网预留网段对应的唯一标识。
    **取值范围**：
    带“-”的标准UUID格式。
  virsubnet_cidr_reservation.virsubnet_id
    string    **参数解释**：
    子网预留网段所在子网的ID。
    **取值范围**：
    带“-”的标准UUID格式。
  virsubnet_cidr_reservation.vpc_id
    string    **参数解释**：
    子网预留网段所在VPC的ID。
    **取值范围**：
    带“-”的标准UUID格式。
  virsubnet_cidr_reservation.ip_version
    integer    **参数解释**：
    子网预留网段的IP版本。
    **取值范围**：
    - 4：IPv4
    - 6：IPv6
  virsubnet_cidr_reservation.cidr
    string    **参数解释**：
    子网预留网段的IP网段。
    **取值范围**：
    CIDR格式，掩码长度最小值为“所属子网的网段掩码 + 2”，最大值为32（IPv4）或128（IPv6）。
  virsubnet_cidr_reservation.name
    string    **参数解释**：
    子网预留网段的名称。
    **取值范围**：
    1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）。
  virsubnet_cidr_reservation.description
    string    **参数解释**：
    子网预留网段的描述信息。
    **取值范围**：
    0-255个字符，不能包含“<”和“>”。
  virsubnet_cidr_reservation.project_id
    string    **参数解释**：
    子网预留网段所属的项目ID。
    **取值范围**：
    不涉及。
  virsubnet_cidr_reservation.created_at
    string    **参数解释**：
    子网预留网段的创建时间。
    **取值范围**：
    UTC时间格式，yyyy-MM-ddTHH:mm:ssZ。
  virsubnet_cidr_reservation.updated_at
    string    **参数解释**：
    子网预留网段最近一次更新的时间。
    **取值范围**：
    UTC时间格式，yyyy-MM-ddTHH:mm:ssZ。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "96579891a62195d2c54054ac43fab0aa",
  "virsubnet_cidr_reservation": {
    "cidr": "192.168.21.96/28",
    "created_at": "2024-09-09T10:20:35Z",
    "description": "for test",
    "id": "987d7959-9c48-ad49-2fdd-bf4146d6ebc4",
    "ip_version": 4,
    "name": "test",
    "project_id": "11e8dd119c77479db890e266e68c1ecf",
    "updated_at": "2024-09-09T10:20:35Z",
    "virsubnet_id": "fb0e2bd6-190f-0d1a-7728-a5f6b1d8dd19",
    "vpc_id": "cef5d621-6c20-d5df-74e8-746271fba734"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
