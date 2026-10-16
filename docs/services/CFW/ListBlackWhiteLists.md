# ListBlackWhiteLists

查询黑白名单列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/black-white-lists`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页显示个数，范围为1-1024
  --list_type
    required    integer    query    黑白名单类型4：黑名单，5：白名单
  --object_id
    required    string    query    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID，type可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得
  --offset
    required    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  --address
    optional    string    query    IP地址
  --address_type
    optional    integer    query    IP地址类型0：ipv4，1:ipv6
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --fw_instance_id
    optional    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --port
    optional    string    query    端口
```

## 请求示例

1. 执行 `hcloud CFW ListBlackWhiteLists --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListBlackWhiteLists --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "address": "value",
    "address_type": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "limit": 1,
    "list_type": 1,
    "object_id": "value",
    "offset": 1,
    "port": "value"
  }
}
```

```bash
hcloud CFW ListBlackWhiteLists --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.offset
    integer    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  data.limit
    integer    每页显示个数，范围为1-1024
  data.total
    integer    查询黑白名单总条数
  data.records.[N].list_id
    string    黑白名单列表id
  data.records.[N].direction
    integer    黑白地址方向0：源地址1：目的地址
  data.records.[N].address_type
    integer    IP地址类型0：ipv4，1:ipv6
  data.records.[N].address
    string    IP地址
  data.records.[N].protocol
    integer    协议类型:TCP为6,UDP为17,ICMP为1,ICMPV6为58,ANY为-1,手动类型不为空，自动类型为空
  data.records.[N].port
    string    端口
  data.records.[N].description
    string    描述
  data.records.[N].created_date
    integer    |- **参数解释**： 黑白名单创建时间。 **取值范围**： 不涉及
  data.records.[N].modified_date
    integer    |- **参数解释**： 黑白名单修改时间。 **取值范围**： 不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 10,
    "offset": 0,
    "records": [
      {
        "address": "1.1.1.1",
        "address_type": 0,
        "created_date": 1765957339000,
        "description": "",
        "direction": 0,
        "list_id": "1310d401-daf5-44f2-8276-f79e1643984d",
        "modified_date": 1765957339000,
        "protocol": 6
      }
    ],
    "total": 1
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
