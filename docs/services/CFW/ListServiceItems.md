# ListServiceItems

查询服务组成员列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/service-items`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页显示个数，范围为1-1024
  --offset
    required    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  --set_id
    required    string    query    服务组id，可通过[获取服务组列表接口](ListServiceSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --fw_instance_id
    optional    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --key_word
    optional    string    query    查询字段，可为服务组成员名称或服务组成员描述的一部分。
  --query_service_set_type
    optional    integer    query    查询服务组类型，0表示自定义服务组，1表示预定义服务组。仅当set_id为预定义服务组id时生效
```

## 请求示例

1. 执行 `hcloud CFW ListServiceItems --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListServiceItems --skeleton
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
    "offset": 1,
    "query_service_set_type": 1,
    "set_id": "value"
  }
}
```

```bash
hcloud CFW ListServiceItems --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    服务组成员总数
  data.set_id
    string    服务组id
  data.records.[N].item_id
    string    服务成员id
  data.records.[N].protocol
    integer    协议类型:TCP为6,UDP为17,ICMP为1,ICMPV6为58,ANY为-1,手动类型不为空，自动类型为空
  data.records.[N].source_port
    string    源端口
  data.records.[N].dest_port
    string    目的端口
  data.records.[N].description
    string    服务成员描述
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
        "description": "",
        "dest_port": "0",
        "item_id": "805b711d-c558-41e3-aab1-a4b8c3f1f90b",
        "protocol": 1,
        "source_port": "0"
      }
    ],
    "set_id": "7cdebed3-af07-494e-a3c2-b88bb8d58b57",
    "total": 1
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200005",
  "error_msg": "操作内容不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
