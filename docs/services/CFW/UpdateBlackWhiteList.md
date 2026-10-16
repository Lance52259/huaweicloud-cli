# UpdateBlackWhiteList

更新黑白名单列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/black-white-list/{{list_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --list_id
    required    string    path    黑白名单列表id，可通过[查询黑白名单列表接口](ListBlackWhiteLists.xml)查询获得，通过返回值中的data.records.list_id（.表示各对象之间层级的区分）获得。
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --fw_instance_id
    optional    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --address
    required    string    body    IP地址
  --address_type
    optional    integer    body    地址类型0：ipv4，1:ipv6
  --description
    optional    string    body    描述
  --direction
    optional    integer    body    地址方向0：源地址1：目的地址
  --port
    optional    string    body    端口
  --protocol
    optional    integer    body    协议类型：TCP为6，UDP为17，ICMP为1，ICMPV6为58，ANY为-1
```

## 请求示例

1. 执行 `hcloud CFW UpdateBlackWhiteList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW UpdateBlackWhiteList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "address": "value",
    "address_type": 1,
    "description": "value",
    "direction": 1,
    "port": "value",
    "protocol": 1
  },
  "path": {
    "list_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

```bash
hcloud CFW UpdateBlackWhiteList --cli-profile=profileName --cli-jsonInput=request.json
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
    "id": "5d37afe6-c5b4-400d-8ff3-a8d6396d7ace",
    "name": "10.1.1.10"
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
