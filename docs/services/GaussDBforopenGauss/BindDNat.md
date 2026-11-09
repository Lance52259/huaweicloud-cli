# BindDNat

绑定/解绑NAT网关。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/dnat`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --action
    required    string    body    **参数解释**:
    操作标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    BIND，表示绑定NAT网关。
    UNBIND，表示解绑NAT网关。
    **默认取值**:
    不涉及。
  --node_id
    required    string    body    **参数解释**:
    需要绑定或者解绑的节点ID。
    **约束限制**:
    分布式仅支持CN节点，集中式不支持日志节点。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --external_service_port
    optional    integer    body    **参数解释**:
    对外提供服务的端口号，可通过弹性公网IP加该端口号的方式连接数据库实例。
    **约束限制**:
    action类型为BIND时必选。
    **取值范围**:
    0~65535。
    **默认取值**:
    不涉及。
  --nat_gateway_id
    optional    string    body    **参数解释**:
    公网NAT网关的ID。
    **约束限制**:
    action类型为BIND时必选。
    NAT网关的虚拟私有云和子网需要和GaussDB数据库实例的虚拟私有云和子网保持一致。
    **取值范围**:
    UUID格式。
    **默认取值**:
    不涉及。
  --public_ip_id
    optional    string    body    **参数解释**:
    弹性公网ID。
    **约束限制**:
    action类型为BIND时必选。
    一个弹性公网IP只能绑定到一个NAT网关。
    **取值范围**:
    UUID格式。
    **默认取值**:
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss BindDNat --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss BindDNat --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "BIND",
    "external_service_port": 3333,
    "nat_gateway_id": "7c914319-2a44-4b43-b121-40d066c5e04d",
    "node_id": "7c914319-2a44-4b43-b121-40d066c5e04dno14",
    "public_ip_id": "7c914319-2a44-4b43-b121-40d066c5e04d"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforopenGauss BindDNat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
