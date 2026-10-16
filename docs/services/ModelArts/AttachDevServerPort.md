# AttachDevServerPort

Lite Server服务器挂载网卡

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dev-servers/{{id}}/attach-ports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：DevServer实例ID。
    **约束限制**：必填。
    **取值范围**：1 - 64字符。
    **默认取值**：不涉及。
  --efi_protocol
    optional    string    body    **参数解释**：efi 协议。
    **约束限制**：不涉及。
    **取值范围**：1 - 64字符。
    **默认取值**：不涉及。
  --enable_efi
    optional    boolean    body    **参数解释**：是否使能efi。
    **约束限制**：不涉及。
    **取值范围**：
    - true：启用efi
    - false：不启用efi
    
    **默认取值**：不涉及。
  --ip_address
    optional    string    body    **参数解释**：端口IP地址。
    **约束限制**：不支持更新。
    **取值范围**：所属网络网段。
    **默认取值**：不涉及。
  --name
    optional    string    body    **参数解释**：网卡名称。
    **约束限制**：不涉及。
    **取值范围**：默认为空，最大长度不超过255。
    **默认取值**：不涉及。
  --network_id
    optional    string    body    **参数解释**：端口子网ID。
    **约束限制**：参数port_id未填时，需要新建网卡进行挂载，此时network_id为必填项。
    **取值范围**：必须是UUID格式的字符串。
    **默认取值**：不涉及。
  --port_id
    optional    string    body    **参数解释**：网卡ID，填该参数时，表明挂载已有网卡，其他参数不用填。
    **约束限制**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --security_groups.[N]
    optional    array<string>    body    **参数解释**：关联安全组ID列表。
    **约束限制**：一个端口默认最多吃吃100个安全组。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts AttachDevServerPort --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts AttachDevServerPort --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "efi_protocol": "value",
    "enable_efi": true,
    "ip_address": "value",
    "name": "value",
    "network_id": "value",
    "port_id": "value",
    "security_groups": [
      {}
    ]
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts AttachDevServerPort --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  mac_addr
    string    **参数解释**：端口MAC地址，由系统分配。
  port_id
    string    **参数解释**：网卡ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  port_state
    string    **参数解释**：端口状态。
    **取值范围**：
    - ACTIVE：端口处于活动状态，可以正常进行网络通信。
    - BUILD：端口正在创建或配置中。
    - DOWN：端口处于非活动状态，不能进行网络通信。
  virsubnet_id
    string    **参数解释**：端口所在子网ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "mac_addr": "fa:16:3e:b1:a1:01",
  "port_id": "e461f141-75df-4fac-903c-0831b1079123",
  "port_state": "ACTIVE",
  "virsubnet_id": "2ef6878e-0cf8-479e-b15d-e8e5b64c9642"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
