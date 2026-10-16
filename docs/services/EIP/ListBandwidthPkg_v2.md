# ListBandwidthPkg

查询带宽加油包列表信息

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/bandwidthpkgs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页返回的个数取值范围：0~[2000]，其中2000为局点差异项，具体取值由局点决定
  --marker
    optional    string    query    分页查询起始的资源ID，为空时为查询第一页
  --offset
    optional    integer    query    分页查询起始的资源序号
```

## 请求示例

```bash
hcloud EIP ListBandwidthPkg/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bandwidthpkgs.[N].resourceId
    string    - 功能说明：加油包ID
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）
  bandwidthpkgs.[N].resourceName
    string    - 功能说明：加油包名称
  bandwidthpkgs.[N].processedTime
    string    - 功能说明：资源创建时间，UTC时间格式：2016-03-28T00:00:00Z
  bandwidthpkgs.[N].bandwidthId
    string    - 功能说明：加油包绑定的原带宽ID
  bandwidthpkgs.[N].pkgSize
    integer    - 功能说明：加油包的大小，即在原始带宽之上提升的带宽大小
    - 取值范围：>1M，pkgSize+原始带宽大小 < 云服务带宽接口限制的带宽上限
  bandwidthpkgs.[N].tenantId
    string    - 功能说明：租户id
  bandwidthpkgs.[N].billingInfo
    string    - 功能说明：加油包订单相关信息格式：非空时值为''orderId:productId''
  bandwidthpkgs.[N].startTime
    string    - 功能说明：加油包起始生效时间，UTC时间格式：2016-03-28T00:00:00Z
    - 取值范围：startTime >= 服务处理请求的时间
  bandwidthpkgs.[N].endTime
    string    - 功能说明：加油包结束时间UTC时间格式：2016-03-28T00:00:00Z
    - 取值范围：startTime < endTime
  bandwidthpkgs.[N].status
    string    - 功能说明：加油包资源状态，仅管理员权限可以变更状态
    - 取值范围：''pending'', ''active'', ''completed'', ''error''
  bandwidthpkgs_links.[N].href
    string    - 链接
  bandwidthpkgs_links.[N].rel
    string    - 翻页标志
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidthpkgs": [
    {
      "bandwidthId": "6c50f312-2eab-4f08-9da2-b41b0801d8be",
      "billingInfo": "CS1810091953KI13V:edcb94a885a84ed3a3fdf8ea4d2741da",
      "endTime": "2018-10-28 21:2:17.465126",
      "pkgSize": "5",
      "processTime": "2018-10-13 20:21:17.465126",
      "resourceID": "0003cb59-eaa4-4c05-85bd-4b4cc806992c",
      "resourceName": "bandwidthpkg-test",
      "startTime": "2018-10-24 21:2:17.465126",
      "status": "pending",
      "tenantId": "e136ddf186a84dff9c5d5364de79f4e4"
    }
  ],
  "bandwidthpkgs_links": [
    {
      "href": "https://vpc.br-iaas-odin1.ulanqab.huawei.com:443/v2/0605767f6f00d5762ff9c001c70e7359/bandwidthpkgs?limit=2000\u0026marker=4fc74637-753f-46cb-af8c-b58528887a79\u0026page_reverse=true",
      "rel": "previous"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
