# CreateVirsubnetCidrReservation

子网预留网段是子网网段范围的IP网段，此IP网段内的IP不会被子网内的实例占用。用户可以通过创建子网预留网段来预留某个IP网段，用于后续的特殊场景使用。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/vpc/virsubnet-cidr-reservations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --virsubnet_cidr_reservation.ip_version
    required    integer    body    **参数解释**：
    子网预留网段的IP版本，支持IPv4和IPv6。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 4：表示IPv4。
    - 6：表示IPv6。
    **默认取值**：
    不涉及。
  --virsubnet_cidr_reservation.virsubnet_id
    required    string    body    **参数解释**：
    子网预留网段所属的子网ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --dry_run
    optional    boolean    body    **参数解释**：
    是否只预检此次请求。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：发送检查请求，不会创建子网预留网段。检查项包括是否填写了必需参数、请求格式、业务限制。如果检查不通过，则返回对应错误。如果检查通过，则返回响应码202。
    - false：发送正常请求，并直接创建子网预留网段。
    **默认取值**：
    false
  --virsubnet_cidr_reservation.cidr
    optional    string    body    **参数解释**：
    子网预留网段的IP网段。
    **约束限制**：
    - CIDR格式，掩码长度最小值为“所属子网的网段掩码 + 2”，最大值为32（IPv4）或128（IPv6）。
    - cidr和mask参数必须输入一个，两者同时输入时不能冲突。
    - 子网预留网段不能包含所属子网的已使用的地址和系统预留地址（子网的第1个和最后2个地址）。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --virsubnet_cidr_reservation.description
    optional    string    body    **参数解释**：
    子网预留网段的描述信息。
    **约束限制**：
    0-255个字符，不能包含“<”和“>”。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --virsubnet_cidr_reservation.mask
    optional    integer    body    **参数解释**：
    子网预留网段的IP网段掩码长度。
    **约束限制**：
    - 整数，预留网段的掩码长度最小值为“所属子网的网段掩码 + 2”，最大值为32（IPv4）或128（IPv6）。
    - cidr和mask参数必须输入一个，两者同时输入时不能冲突。
    - 子网预留网段不能包含所属子网的已使用的地址和系统预留地址（子网的第1个和最后2个地址）。
    - 指定掩码长度创建预留网段，最后mask与子网掩码的差值长度的bit位由系统自动分配，例如子网cidr为192.168.21.0/24，子网掩码长度24，指定预留网段长度为27，差值长度27 - 24 = 3，即第25,26,27这3个bit位由系统自动分配。例如：
      - 第25-27的bit位分配为011，最终创建出的子网预留网段cidr是192.168.21.96/27，其中96转为二进制是0110 0000；
      - 第25-27的bit位分配为110，最终创建出的子网预留网段cidr是192.168.21.192/27，其中192转为二进制是1100 0000。
    
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --virsubnet_cidr_reservation.name
    optional    string    body    **参数解释**：
    子网预留网段的名称。
    **约束限制**：
    1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud VPC CreateVirsubnetCidrReservation/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC CreateVirsubnetCidrReservation/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dry_run": true,
    "virsubnet_cidr_reservation": {
      "cidr": "value",
      "description": "value",
      "ip_version": 1,
      "mask": 1,
      "name": "value",
      "virsubnet_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VPC CreateVirsubnetCidrReservation/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
"{\n    \"virsubnet_cidr_reservation\": {\n        \"id\": \"ed4edb94-754c-7848-bb77-2d381906c535\",\n        \"virsubnet_id\": \"fb0e2bd6-190f-0d1a-7728-a5f6b1d8dd19\",\n        \"vpc_id\": \"cef5d621-6c20-d5df-74e8-746271fba734\",\n        \"ip_version\": 4,\n        \"cidr\": \"192.168.21.96/28\",\n        \"name\": \"test\",\n        \"description\": \"for test\",\n        \"project_id\": \"11e8dd119c77479db890e266e68c1ecf\",\n        \"created_at\": \"2024-09-09T11:56:27Z\",\n        \"updated_at\": \"2024-09-09T11:56:27Z\",\n    },\n    \"request_id\": \"fd48620df5f57b04917f2cc5ebeaf277\"\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
