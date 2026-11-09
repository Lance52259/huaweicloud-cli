# BatchCreateBlackWhiteList

批量添加黑白名单列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/black-white-lists`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --list_items.[N].address
    required    string    body    **参数解释**：
    IP地址
    **约束限制**：
    不涉及
     **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --list_items.[N].direction
    required    integer    body    **参数解释**：
    地址方向
    **约束限制**：
    不涉及
     **取值范围**：
    0：源地址
    1：目的地址
    **默认取值**：
    不涉及
  --list_items.[N].protocol
    required    integer    body    **参数解释**：
    协议类型
    **约束限制**：
    不涉及
     **取值范围**：
    -1：ANY
    1：ICMP
    6：TCP
    17：UDP
    58：ICMPV6
    132：SCTP
    手动类型不为空，自动类型为空
    **默认取值**：
    不涉及
  --list_type
    required    integer    body    **参数解释**：
    黑白名单列表类型
    **约束限制**：
    不涉及
    **取值范围**：
    4：黑名单
    5：白名单
    **默认取值**：
    不涉及
  --object_id
    required    string    body    **参数解释**：
    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用查询防火墙实例接口获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID，type可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得
    **约束限制**：
    不涉及
     **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --list_items.[N].address_type
    optional    integer    body    **参数解释**：
    IP地址类型
    **约束限制**：
    不涉及
     **取值范围**：
     0：IPV4
     1：IPV6
    **默认取值**：
    不涉及
  --list_items.[N].description
    optional    string    body    **参数解释**：
    描述
    **约束限制**：
    不涉及
     **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --list_items.[N].port
    optional    string    body    **参数解释**：
    端口
    **约束限制**：
    不涉及
     **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW BatchCreateBlackWhiteList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW BatchCreateBlackWhiteList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "list_items": [
      {
        "address": "1.1.1.1",
        "address_type": 0,
        "description": "string",
        "direction": 0,
        "port": "string",
        "protocol": 6
      }
    ],
    "list_type": 0,
    "object_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CFW BatchCreateBlackWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.duplicated_list.[N].address
    string    **参数解释**：
    IP地址
    **约束限制**：
    不涉及
     **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.duplicated_list.[N].address_type
    integer    **参数解释**：
    IP地址类型
    **约束限制**：
    不涉及
     **取值范围**：
     0：IPV4
     1：IPV6
    **默认取值**：
    不涉及
  data.duplicated_list.[N].description
    string    **参数解释**：
    描述
    **约束限制**：
    不涉及
     **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.duplicated_list.[N].direction
    integer    **参数解释**：
    地址方向
    **约束限制**：
    不涉及
     **取值范围**：
    0：源地址
    1：目的地址
    **默认取值**：
    不涉及
  data.duplicated_list.[N].port
    string    **参数解释**：
    端口
    **约束限制**：
    不涉及
     **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.duplicated_list.[N].protocol
    integer    **参数解释**：
    协议类型
    **约束限制**：
    不涉及
     **取值范围**：
    -1：ANY
    1：ICMP
    6：TCP
    17：UDP
    58：ICMPV6
    132：SCTP
    手动类型不为空，自动类型为空
    **默认取值**：
    不涉及
  data.failed_list.[N].address
    string    **参数解释**：
    IP地址
    **约束限制**：
    不涉及
     **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.failed_list.[N].address_type
    integer    **参数解释**：
    IP地址类型
    **约束限制**：
    不涉及
     **取值范围**：
     0：IPV4
     1：IPV6
    **默认取值**：
    不涉及
  data.failed_list.[N].description
    string    **参数解释**：
    描述
    **约束限制**：
    不涉及
     **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.failed_list.[N].direction
    integer    **参数解释**：
    地址方向
    **约束限制**：
    不涉及
     **取值范围**：
    0：源地址
    1：目的地址
    **默认取值**：
    不涉及
  data.failed_list.[N].port
    string    **参数解释**：
    端口
    **约束限制**：
    不涉及
     **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.failed_list.[N].protocol
    integer    **参数解释**：
    协议类型
    **约束限制**：
    不涉及
     **取值范围**：
    -1：ANY
    1：ICMP
    6：TCP
    17：UDP
    58：ICMPV6
    132：SCTP
    手动类型不为空，自动类型为空
    **默认取值**：
    不涉及
  data.success_list.[N].address
    string    **参数解释**：
    IP地址
    **约束限制**：
    不涉及
     **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.success_list.[N].address_type
    integer    **参数解释**：
    IP地址类型
    **约束限制**：
    不涉及
     **取值范围**：
     0：IPV4
     1：IPV6
    **默认取值**：
    不涉及
  data.success_list.[N].description
    string    **参数解释**：
    描述
    **约束限制**：
    不涉及
     **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.success_list.[N].direction
    integer    **参数解释**：
    地址方向
    **约束限制**：
    不涉及
     **取值范围**：
    0：源地址
    1：目的地址
    **默认取值**：
    不涉及
  data.success_list.[N].port
    string    **参数解释**：
    端口
    **约束限制**：
    不涉及
     **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.success_list.[N].protocol
    integer    **参数解释**：
    协议类型
    **约束限制**：
    不涉及
     **取值范围**：
    -1：ANY
    1：ICMP
    6：TCP
    17：UDP
    58：ICMPV6
    132：SCTP
    手动类型不为空，自动类型为空
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "duplicated_list": [],
    "failed_list": [],
    "success_list": [
      {
        "address": "1.2.3.4",
        "address_type": 0,
        "direction": 0,
        "port": "1-65535",
        "protocol": -1
      },
      {
        "address": "2.3.4.5",
        "address_type": 0,
        "direction": 0,
        "port": "1-65535",
        "protocol": -1
      },
      {
        "address": "3.4.5.6",
        "address_type": 0,
        "direction": 0,
        "port": "1-65535",
        "protocol": -1
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
