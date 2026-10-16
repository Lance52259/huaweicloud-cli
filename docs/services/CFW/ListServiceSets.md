# ListServiceSets

获取服务组列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/service-sets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页查询个数，范围为1-1024
  --object_id
    required    string    query    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID，type可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得
  --offset
    required    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --fw_instance_id
    optional    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --key_word
    optional    string    query    关键字，可使用功能服务组名称和服务组描述的一部分
  --query_service_set_type
    optional    integer    query    查询服务组类型，0表示自定义服务组，1表示预定义服务组
```

## 请求示例

1. 执行 `hcloud CFW ListServiceSets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListServiceSets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "key_word": "value",
    "limit": 1,
    "object_id": "value",
    "offset": 1,
    "query_service_set_type": 1
  }
}
```

```bash
hcloud CFW ListServiceSets --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    查询服务组总数
  data.records.[N].set_id
    string    服务组id
  data.records.[N].name
    string    服务组名称
  data.records.[N].description
    string    服务组描述
  data.records.[N].service_set_type
    integer    服务组类型，0表示自定义服务组，1表示常用WEB服务，2表示常用远程登录和PING，3表示常用数据库
  data.records.[N].ref_count
    integer    服务组被规则引用次数
  data.records.[N].project_id
    string    项目ID
  data.records.[N].protocols.[N]
    array<integer>    协议列表，协议类型：TCP为6，UDP为17，ICMP为1，ICMPV6为58，ANY为-1,type为0手动类型时不能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 50,
    "offset": 0,
    "records": [
      {
        "name": "test",
        "project_id": "2349ba469daf4b7daf268bb0261d18b0",
        "protocols": [
          6
        ],
        "ref_count": 2,
        "service_set_type": 0,
        "set_id": "6f475bad-5d33-45d1-98f8-c79f2f308d5a"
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
