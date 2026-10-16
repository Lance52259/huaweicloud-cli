# AddBlackWhiteList

创建黑白名单规则

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/black-white-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --fw_instance_id
    optional    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --address
    required    string    body    IP地址
  --address_type
    required    integer    body    IP地址类型 0：ipv4，1:ipv6
  --direction
    required    integer    body    地址方向0：源地址1：目的地址
  --list_type
    required    integer    body    黑白名单类型4：黑名单，5：白名单
  --object_id
    required    string    body    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID，type可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得
  --port
    required    string    body    目的端口
  --protocol
    required    integer    body    协议类型：TCP为6，UDP为17，ICMP为1，ICMPV6为58，ANY为-1,手动类型不为空，自动类型为空
  --description
    optional    string    body    描述
```

## 请求示例

1. 执行 `hcloud CFW AddBlackWhiteList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW AddBlackWhiteList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "address": "value",
    "address_type": 1,
    "description": "value",
    "direction": 1,
    "list_type": 1,
    "object_id": "value",
    "port": "value",
    "protocol": 1
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

```bash
hcloud CFW AddBlackWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    黑白名单id
  data.name
    string    黑白名单的地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "6e91797b-05bd-4c69-9454-6af905178729",
    "name": "10.10.1.3"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.0020016",
  "error_msg": "实例状态错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
