# ListFlavors

查询DDM可用区规格信息详情。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_id
    required    string    query    引擎id,通过查询DDM引擎信息接口获取。
  --limit
    optional    integer    query    分页参数：每页多少条 [大于0且小于等于128]。默认值是128。
  --offset
    optional    integer    query    分页参数：起始值 [大于等于0] 。默认值是0。
```

## 请求示例

```bash
hcloud DDM ListFlavors --cli-profile=profileName --project_id=value --engine_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  computeFlavorGroups.[N].groupType
    string    计算资源架构类型，目前分X86和ARM两种。
  computeFlavorGroups.[N].computeFlavors.[N].id
    string    规格id。
  computeFlavorGroups.[N].computeFlavors.[N].typeCode
    string    资源类型编码。
  computeFlavorGroups.[N].computeFlavors.[N].code
    string    DDM内部记录的虚机规格类型。
  computeFlavorGroups.[N].computeFlavors.[N].iaasCode
    string    iaas记录的虚机规格类型。
  computeFlavorGroups.[N].computeFlavors.[N].cpu
    string    cpu核数。
  computeFlavorGroups.[N].computeFlavors.[N].mem
    string    内存大小,单位:G。
  computeFlavorGroups.[N].computeFlavors.[N].maxConnections
    string    最大连接数。
  computeFlavorGroups.[N].computeFlavors.[N].serverType
    string    计算资源服务类型。
  computeFlavorGroups.[N].computeFlavors.[N].architecture
    string    计算资源架构类型，目前分X86和ARM两种。
  computeFlavorGroups.[N].computeFlavors.[N].azStatus
    object    可用区状态。
  computeFlavorGroups.[N].computeFlavors.[N].regionStatus
    string    局点状态。
  computeFlavorGroups.[N].computeFlavors.[N].groupType
    string    计算资源架构类型，目前分X86和ARM两种。
  computeFlavorGroups.[N].computeFlavors.[N].dbType
    string    服务引擎类型。
  computeFlavorGroups.[N].computeFlavors.[N].extendFields
    object    扩展字段，目前存储可用区相关信息。
  computeFlavorGroups.[N].offset
    integer    分页参数: 起始值。
  computeFlavorGroups.[N].limit
    integer    分页参数：每页多少条。
  computeFlavorGroups.[N].total
    integer    计算类型规格总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "computeFlavorGroups": [
    {
      "computeFlavors": [
        {
          "architecture": "X86",
          "azStatus": {
            "az1xahz": "normal",
            "az2.dc0": "unsupported",
            "az2xahz": "normal",
            "az3xahz": "normal"
          },
          "code": "ddm.c3.large.2",
          "cpu": "2",
          "dbType": "DDM",
          "extendFields": {
            "azCode": "az2.dc0,az3xahz,az2xahz,az1xahz",
            "azDescription": "az2.dc0,az3xahz,az2xahz,az1xahz"
          },
          "iaasCode": "c3.large.2",
          "id": "8f2e696c-a9c1-30bd-af90-25522bc67606",
          "maxConnections": "null",
          "mem": "4",
          "regionStatus": "normal",
          "serverType": "KVM",
          "typeCode": "hws.resource.type.ddm"
        }
      ],
      "groupType": "X86",
      "limit": 128,
      "offset": 0,
      "total": 6
    },
    {
      "computeFlavors": [
        {
          "architecture": "ARM",
          "azStatus": {
            "az1xahz": "normal",
            "az2.dc0": "unsupported",
            "az2xahz": "normal",
            "az3xahz": "normal"
          },
          "code": "ddm.rc6.large.2",
          "cpu": "4",
          "dbType": "DDM",
          "extendFields": {
            "azCode": "az2.dc0,az3xahz,az2xahz,az1xahz",
            "azDescription": "az2.dc0,az3xahz,az2xahz,az1xahz"
          },
          "groupType": "null",
          "iaasCode": "kc1.xlarge.2",
          "id": "87a6cb8b-0c56-3e16-a91d-9b680a1f8b7f",
          "maxConnections": "null",
          "mem": "8",
          "regionStatus": "normal",
          "serverType": "KVM",
          "typeCode": "hws.resource.type.ddm"
        }
      ],
      "groupType": "ARM",
      "limit": 128,
      "offset": 0,
      "total": 3
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
