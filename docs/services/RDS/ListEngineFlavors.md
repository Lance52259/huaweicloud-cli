# ListEngineFlavors

查询实例可变更规格

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/available-flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud RDS ListEngineFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListEngineFlavors --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud RDS ListEngineFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
