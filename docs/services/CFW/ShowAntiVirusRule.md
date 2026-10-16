# ShowAntiVirusRule

获取防火墙反病毒规则信息

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/anti-virus/rule`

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
    required    string    query    防护对象ID，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID。此处仅取type为1的防护对象id，可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得。
  --offset
    required    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于0，首页时为空，非首页时不为空
  --engine_type
    optional    integer    query    废弃字段
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
```

## 请求示例

1. 执行 `hcloud CFW ShowAntiVirusRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ShowAntiVirusRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine_type": 1,
    "enterprise_project_id": "value",
    "limit": 1,
    "object_id": "value",
    "offset": 1
  }
}
```

```bash
hcloud CFW ShowAntiVirusRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    反病毒规则id
  data.name
    string    反病毒规则名称
  data.scan_protocol_configs.[N].action
    integer    反病毒动作，0：观察 1：拦截 2：禁用
  data.scan_protocol_configs.[N].protocol_type
    integer    协议类型，包括0：HTTP、1：SMTP、2： POP3、3：IMAP4、4：FTP、5：SMB、6：恶意访问、7：IM
  data.total
    integer    反病毒扫描协议列表总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "scan_protocol_configs": [
      {
        "action": 0,
        "protocol_type": 0
      },
      {
        "action": 1,
        "protocol_type": 1
      },
      {
        "action": 2,
        "protocol_type": 2
      },
      {
        "action": 2,
        "protocol_type": 4
      },
      {
        "action": 2,
        "protocol_type": 3
      },
      {
        "action": 2,
        "protocol_type": 6
      },
      {
        "action": 2,
        "protocol_type": 5
      }
    ],
    "total": 7
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
