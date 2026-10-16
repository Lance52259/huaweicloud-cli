# ListDdmFlavors

查询DDM可用区规格信息

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --available_zones
    optional    string    query    可用区，多个用","分割，如cn-southwest-244a,cn-southwest-244b。请参见地区和终端节点(https://console.huaweicloud.com/apiexplorer/#/endpoint/DDM)。
  --engine_id
    optional    string    query    引擎ID,通过查询DDM引擎信息接口获取，引擎ID与引擎版本至少指定一个
  --engine_version
    optional    string    query    引擎版本,通过查询DDM引擎信息接口获取，引擎ID与引擎版本至少指定一个
  --limit
    optional    integer    query    查询个数上限值。取值范围：1~128。不传该参数时，默认值为10。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0。取值必须为数字，且不能为负数。
```

## 请求示例

1. 执行 `hcloud DDM ListDdmFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ListDdmFlavors --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "available_zones": "value",
    "engine_id": "value",
    "engine_version": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DDM ListDdmFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flavor_groups.[N].group_type
    string    计算资源架构类型，目前分X86和ARM两种。
  flavor_groups.[N].flavors.[N].id
    string    规格id。
  flavor_groups.[N].flavors.[N].spec_code
    string    资源规格编码。
  flavor_groups.[N].flavors.[N].vcpus
    string    CPU大小。例如：1表示1U。
  flavor_groups.[N].flavors.[N].ram
    string    内存大小，单位:GB。
  flavor_groups.[N].flavors.[N].az_infos.[N].code
    string    可用区CODE
  flavor_groups.[N].flavors.[N].az_infos.[N].description
    string    可用区描述
  flavor_groups.[N].flavors.[N].az_infos.[N].status
    string    可用区状态
  flavor_groups.[N].flavors.[N].az_infos.[N].support_ipv6
    boolean    是否支持IPV6
  flavor_groups.[N].offset
    integer    分页参数: 起始值。
  flavor_groups.[N].limit
    integer    分页参数：每页多少条。
  flavor_groups.[N].total
    integer    计算类型规格总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavor_groups": [
    {
      "flavors": [
        {
          "az_infos": [
            {
              "code": "cn-north-7a",
              "description": "可用区1",
              "status": "normal",
              "support_ipv6": true
            }
          ],
          "id": "a615922f-0ed8-369e-aad4-a595185febba",
          "ram": "8",
          "spec_code": "ddm.c6.xlarge.2",
          "vcpus": "4"
        }
      ],
      "group_type": "X86",
      "limit": 1,
      "offset": 0,
      "total": 4
    },
    {
      "flavors": [
        {
          "az_infos": [
            {
              "code": "cn-north-7a",
              "description": "可用区1",
              "status": "normal",
              "support_ipv6": true
            }
          ],
          "id": "29624422-c7d9-384c-afe1-8bda5e89c5cd",
          "ram": "4",
          "spec_code": "ddm.kc1.large.2",
          "vcpus": "2"
        }
      ],
      "group_type": "ARM",
      "limit": 1,
      "offset": 0,
      "total": 5
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
