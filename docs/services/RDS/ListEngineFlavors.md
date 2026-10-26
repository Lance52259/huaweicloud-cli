# ListEngineFlavors

查询实例可变更规格

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/available-flavors`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --availability_zone_ids
    required    string    query    可用区，多个用","分割，如cn-southwest-244a,cn-southwest-244b
  --ha_mode
    required    string    query    模式，包括如下类型：
    ha：主备实例。
    replica：只读实例。
    single：单实例。
  --flavor_category_type
    optional    string    query    规格类型，包括如下类型：simple、dec
  --is_rha_flavor
    optional    boolean    query    是否显示高可用只读类型
  --limit
    optional    integer    query    查询个数上限值。
    取值范围：1~100。
    不传该参数时，默认查询前100条信息。
  --offset
    optional    integer    query    索引位置，偏移量。
    从第一条数据偏移offset条数据后开始查询，默认为0。
    取值必须为数字，且不能为负数。
  --spec_code_like
    optional    string    query    性能规格,如rds.dec.pg.s1.medium，模糊匹配该规格类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListEngineFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListEngineFlavors --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "availability_zone_ids": "value",
    "flavor_category_type": "value",
    "ha_mode": "value",
    "is_rha_flavor": true,
    "limit": 1,
    "offset": 1,
    "spec_code_like": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListEngineFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "optional_flavors": [
    {
      "az_status": {
        "cn-southwest-244a": "abandon"
      },
      "group_type": "normalLocalssd",
      "ram": "4",
      "spec_code": "rds.mysql.sld2.large.rha.rr",
      "supported_ipv6": false,
      "type_code": "hws.resource.type.rds.vm",
      "vcpus": "2"
    },
    {
      "az_status": {
        "cn-southwest-244a": "abandon"
      },
      "group_type": "normalLocalssd",
      "max_connection": "2500",
      "qps": "13237",
      "ram": "8",
      "spec_code": "rds.mysql.sld4.large.rha.rr",
      "supported_ipv6": false,
      "tps": "662",
      "type_code": "hws.resource.type.rds.vm",
      "vcpus": "2"
    }
  ]
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
