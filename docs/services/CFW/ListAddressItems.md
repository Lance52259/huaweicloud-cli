# ListAddressItems

查询地址组成员

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/address-items`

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
    required    string    query    地址组id，可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
  --address
    optional    string    query    IP地址
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --fw_instance_id
    optional    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --key_word
    optional    string    query    关键字，包括地址组成员名称或描述的一部分
  --query_address_set_type
    optional    integer    query    查询地址组类型，0表示自定义地址组，1表示预定义地址组
```

## 请求示例

1. 执行 `hcloud CFW ListAddressItems --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListAddressItems --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "address": "value",
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "key_word": "value",
    "limit": 1,
    "offset": 1,
    "query_address_set_type": 1,
    "set_id": "value"
  }
}
```

```bash
hcloud CFW ListAddressItems --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    地址组成员总数
  data.set_id
    string    地址组id
  data.records.[N].item_id
    string    地址组成员id
  data.records.[N].name
    string    地址组成员name
  data.records.[N].description
    string    描述
  data.records.[N].address_type
    integer    地址组类型，0 ipv4,1 ipv6
  data.records.[N].address
    string    地址信息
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
        "description": "",
        "item_id": "294fab71-34bf-4858-a380-8f7530e1c816"
      }
    ],
    "set_id": "8773c082-2a6c-4529-939a-edc28ef1a67c",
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
