# ListAddressSetDetail

查询地址组详细

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/address-sets/{{set_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --set_id
    required    string    path    地址组id，可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --fw_instance_id
    optional    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --query_address_set_type
    optional    integer    query    查询地址组类型，0表示自定义地址组，1表示预定义地址组
```

## 请求示例

1. 执行 `hcloud CFW ListAddressSetDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListAddressSetDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "set_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "query_address_set_type": 1
  }
}
```

```bash
hcloud CFW ListAddressSetDetail --cli-profile=profileName --cli-jsonInput=request.json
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
  data.description
    string    地址组描述
  data.address_set_type
    integer    地址组类型，0表示自定义地址组，1表示WAF回源IP地址组，2表示DDoS回源IP地址组，3表示NAT64转换地址组
  data.address_type
    integer    地址类型0 ipv4，1 ipv6
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "address_set_type": 0,
    "address_type": 0,
    "description": "",
    "id": "cf18f0b1-0ce7-4eb8-83b6-4b33c8448e16",
    "name": "ABC"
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
