# ListOtaPackageInfo

用户可调用此接口查询关联OBS对象的升级包列表
使用前提：使用该API需要您授权设备接入服务(IoTDA)的实例访问对象存储服务(OBS)以及 密钥管理服务(KMS Administrator)的权限。在“[[统一身份认证服务（IAM）](https://console.huaweicloud.com/iam)](tag:hws)[[统一身份认证服务（IAM）](https://console-intl.huaweicloud.com/iam)](tag:hws_hk) - 委托”中将委托名称为iotda_admin_trust的委托授权KMS Administrator和OBS OperateAccess

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/ota-upgrades/packages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --package_type
    required    string    query    **参数说明**：升级包类型。
    **取值范围**：软件包必须设置为：softwarePackage，固件包必须设置为：firmwarePackage, OTA模块升级包必须设置为：modulePackage。
  --app_id
    optional    string    query    **参数说明**：资源空间ID。存在多资源空间的用户需要使用该接口时，建议携带该参数指定查询指定资源空间的升级包列表。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数。
    **取值范围**：1-50的整数，默认值为10。
  --marker
    optional    string    query    **参数说明**：上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。**取值范围**：长度为24的十六进制字符串，默认值为ffffffffffffffffffffffff。
  --offset
    optional    integer    query    **参数说明**：表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。 **取值范围**：0-500的整数，默认为0。
  --product_id
    optional    string    query    **参数说明**：设备关联的产品ID，用于唯一标识一个产品模型，创建产品后获得。方法请参见 [[创建产品](https://support.huaweicloud.com/api-iothub/iot_06_v5_0050.html)](tag:hws)[[创建产品](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0050.html)](tag:hws_hk)。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --version
    optional    string    query    **参数说明**：升级包版本号。
    **取值范围**：长度不超过256，只允许字母、数字、下划线（_）、连接符（-）、英文点（.）的组合。
```

## 请求示例

1. 执行 `hcloud IoTDA ListOtaPackageInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListOtaPackageInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "package_type": "value",
    "product_id": "value",
    "version": "value"
  }
}
```

```bash
hcloud IoTDA ListOtaPackageInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  packages.[N].package_id
    string    **参数说明**：升级包ID，用于唯一标识一个升级包。由物联网平台分配获得。
    **取值范围**：长度不超过36，只允许字母、数字、连接符（-）的组合。
  packages.[N].app_id
    string    **参数说明**：资源空间ID。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  packages.[N].package_type
    string    **参数说明**：升级包类型。
    **取值范围**：软件包必须设置为：softwarePackage，固件包必须设置为：firmwarePackage。
  packages.[N].product_id
    string    **参数说明**：设备关联的产品ID，用于唯一标识一个产品模型，创建产品后获得。方法请参见 [[创建产品](https://support.huaweicloud.com/api-iothub/iot_06_v5_0050.html)](tag:hws)[[创建产品](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0050.html)](tag:hws_hk)。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  packages.[N].product_name
    string    设备关联的产品名称
  packages.[N].module_name
    string    **参数说明**：OTA模块名称，产品下唯一且不可修改。
    **取值范围**：长度不超过64，号只允许字母、数字、下划线（_）、连接符（-）、英文点（.）的组合。
  packages.[N].version
    string    **参数说明**：升级包版本号。
    **取值范围**：长度不超过256，只允许字母、数字、下划线（_）、连接符（-）、英文点（.）的组合。
  packages.[N].support_source_versions.[N]
    array<string>    **参数说明**：支持用于升级此版本包的设备源版本号列表。最多支持20个源版本号。
    **取值范围**：源版本号列表，源版本号只允许字母、数字、下划线（_）、连接符（-）、英文点（.）的组合。
  packages.[N].description
    string    **参数说明**：用于描述升级包的功能等信息。
    **取值范围**：长度不超过1024。
  packages.[N].custom_info
    string    **参数说明**：推送给设备的自定义信息。添加该升级包完成，并创建升级任务后，物联网平台向设备下发升级通知时，会下发该自定义信息给设备。
    **取值范围**：长度不超过4096。
  packages.[N].create_time
    string    软固件包上传到物联网平台的时间，格式："yyyyMMdd'T'HHmmss'Z'"。
  page.count
    integer    满足查询条件的记录总数。
  page.marker
    string    本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "packages": [
    {
      "app_id": "61f7e74d036aca5be29e1ed4",
      "create_time": "20230211T121212Z",
      "custom_info": "更新了XX功能，修复了XXXX问题",
      "description": "package for version V1.0 and V1.1",
      "package_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
      "package_type": "firmwarePackage",
      "product_id": "5ba24f5ebbe8f56f5a14f605",
      "support_source_versions": [
        "V1.0",
        "V1.1"
      ],
      "version": "V2.0"
    }
  ],
  "page": {
    "count": 10,
    "marker": "5c90fa7d3c4e4405e8525079"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
