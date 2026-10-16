# ListAddressSets

查询地址组列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/address-sets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页显示个数，范围为1-1024
  --object_id
    required    string    query    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID，type可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得
  --offset
    required    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  --address
    optional    string    query    IP地址
  --address_set_type
    optional    integer    query    地址组类型，0表示自定义地址组，1表示WAF回源IP地址组，2表示DDoS回源IP地址组，3表示NAT64转换地址组
  --address_type
    optional    integer    query    地址类型0 ipv4，1 ipv6
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --fw_instance_id
    optional    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --key_word
    optional    string    query    关键字，包括地址组名称或描述的一部分
  --query_address_set_type
    optional    integer    query    查询地址组类型，0表示自定义地址组，1表示预定义地址组，当address_set_type不为0时，query_address_set_type为1时才可以生效。
```

## 请求示例

1. 执行 `hcloud CFW ListAddressSets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListAddressSets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "address": "value",
    "address_set_type": 1,
    "address_type": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "key_word": "value",
    "limit": 1,
    "object_id": "value",
    "offset": 1,
    "query_address_set_type": 1
  }
}
```

```bash
hcloud CFW ListAddressSets --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    地址组总数
  data.records.[N].set_id
    string    地址组id
  data.records.[N].ref_count
    integer    地址组被规则引用次数
  data.records.[N].description
    string    描述信息
  data.records.[N].address_type
    integer    地址类型0 ipv4，1 ipv6
  data.records.[N].object_id
    string    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID，type可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得
  data.records.[N].address_set_type
    integer    地址组类型，0表示自定义地址组，1表示WAF回源IP地址组，2表示DDoS回源IP地址组，3表示NAT64转换地址组
  data.records.[N].name
    string    地址组名称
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
        "address_set_type": 0,
        "address_type": 0,
        "description": "",
        "name": "test",
        "object_id": "cf18f0b1-0ce7-4eb8-83b6-4b33c8448e16",
        "ref_count": 0,
        "set_id": "50da1eff-e58d-4380-b899-a78f94137d3b"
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
