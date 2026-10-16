# ListIpBlacklist

获取防火墙实例中已经导入的IP黑名单信息，标准版防火墙只会显示一条EIP的记录，专业版防火墙可能显示EIP、NAT或EIP和NAT的记录，根据导入的情况确定。

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/ptf/ip-blacklist`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --limit
    required    integer    query    在分页查询的情况下，每页查询的记录条数，范围为1-1024
  --offset
    required    integer    query    数据查询的偏移量，在分页查询的时候使用，指定查询记录的起始位置，必须为数字，取值范围为大于等于0
```

## 请求示例

```bash
hcloud CFW ListIpBlacklist --cli-profile=profileName --project_id=value --fw_instance_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.limit
    integer    一次查询返回的记录条数，调用接口时赋值
  data.offset
    integer    本次查询结果返回后下次查询的偏移
  data.records.[N].name
    string    IP黑名单的文件名，对应导出时的文件名
  data.records.[N].effect_scope.[N]
    array<integer>    IP黑名单的生效范围，1表示EIP，2表示NAT
  data.records.[N].import_status
    integer    IP黑名单的导入状态，有三种状态：2：生成中、1：成功、0：失败。
  data.records.[N].import_time
    integer    IP黑名单的导入时间
  data.records.[N].error_message
    string    导入失败的错误信息
  data.total
    integer    防火墙实例中IP黑名单的总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"查询成功的示例：\n{\n  \"data\": {\n    \"limit\": 50,\n    \"offset\": 0,\n    \"records\": [\n      {\n        \"name\": \"ip-blacklist-eip.txt\",\n        \"effect_scope\": [\n          1 ],\n        \"import_status\": 1,\n        \"import_time\": 1740995060000,\n        \"error_message\": \"time out\"\n      }\n    ],\n    \"total\": 1\n  }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
