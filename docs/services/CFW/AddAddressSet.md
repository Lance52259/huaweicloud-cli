# AddAddressSet

添加地址组

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/address-set`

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
  --name
    required    string    body    地址组名称
  --object_id
    required    string    body    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID，type可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得，此处只能使用type为0的防护对象id
  --address_type
    optional    integer    body    **参数解释**：
    地址类型
    **约束限制**：
    不涉及
    **取值范围**：
    - 0：IPv4
    - 1：IPv6
    **默认取值**：
    0：IPv4
  --description
    optional    string    body    地址组描述
```

## 请求示例

1. 执行 `hcloud CFW AddAddressSet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW AddAddressSet --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "address_type": 1,
    "description": "value",
    "name": "value",
    "object_id": "value"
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
hcloud CFW AddAddressSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    地址组id
  data.name
    string    地址组名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "9dffcd62-23bf-4456-83fa-80fa0fee47db",
    "name": "name"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00900020",
  "error_msg": "地址组超过最大数量限制"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
