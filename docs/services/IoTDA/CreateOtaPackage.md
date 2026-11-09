# CreateOtaPackage

用户可调用此接口创建升级包关联OBS对象
使用前提：使用该API需要您授权设备接入服务(IoTDA)的实例访问对象存储服务(OBS)以及 密钥管理服务(KMS Administrator)的权限。在“[[统一身份认证服务（IAM）](https://console.huaweicloud.com/iam)](tag:hws)[[统一身份认证服务（IAM）](https://console-intl.huaweicloud.com/iam)](tag:hws_hk) - 委托”中将委托名称为iotda_admin_trust的委托授权KMS Administrator和OBS OperateAccess

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/ota-upgrades/packages`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --app_id
    required    string    body    **参数说明**：资源空间ID。存在多资源空间的用户需要使用该接口时，建议携带该参数指定创建的升级包归属到哪个资源空间下。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --package_type
    required    string    body    **参数说明**：升级包类型。
    **取值范围**：软件包必须设置为：softwarePackage，固件包必须设置为：firmwarePackage, 模块包必须设置为：modulePackage。
  --product_id
    required    string    body    **参数说明**：设备关联的产品ID，用于唯一标识一个产品模型，创建产品后获得。方法请参见 [[创建产品](https://support.huaweicloud.com/api-iothub/iot_06_v5_0050.html)](tag:hws)[[创建产品](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0050.html)](tag:hws_hk)。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --version
    required    string    body    **参数说明**：升级包版本号。
    **取值范围**：长度不超过256，只允许字母、数字、下划线（_）、连接符（-）、英文点（.）的组合。
  --custom_info
    optional    string    body    **参数说明**：推送给设备的自定义信息。添加该升级包完成，并创建升级任务后，物联网平台向设备下发升级通知时，会下发该自定义信息给设备。
    **取值范围**：长度不超过4096。
  --description
    optional    string    body    **参数说明**：用于描述升级包的功能等信息。
    **取值范围**：长度不超过1024。
  --file_location.obs_location.bucket_name
    optional    string    body    **参数说明**：OBS桶名称。
    **取值范围**：长度最小为3，最大为63，只允许小写字母、数字、连接符（-）、英文点（.）的组合。
  --file_location.obs_location.object_key
    optional    string    body    **参数说明**：OBS对象名称(包含文件夹路径)。
    **取值范围**：长度不超过1024。
  --file_location.obs_location.region_name
    optional    string    body    **参数说明**：OBS所在区域。您可以从[[地区和终端节点](https://developer.huaweicloud.com/endpoint?OBS)](tag:hws)[[地区和终端节点](https://developer.huaweicloud.com/intl/zh-cn/endpoint?OBS)](tag:hws_hk)中查询服务的终端节点。
    **取值范围**：长度不超过256，只允许字母、数字、连接符（-）的组合。
  --file_location.obs_location.sign
    optional    string    body    **参数说明**：SHA256算法计算出的升级包签名值。添加该升级包完成，并创建升级任务后，物联网平台向设备下发升级通知时，会下发该签名给设备。
    **取值范围**：长度为64，只允许大小写字母a到f、数字的组合。
  --file_location.obs_location.sign_method
    optional    string    body    **参数说明**：
    **取值范围**：只支持SHA256,不携带默认为SHA256。
  --module_name
    optional    string    body    **参数说明**：OTA模块名称，产品下唯一且不可修改。当package_type为modulePackage时，支持该参数
    **取值范围**：长度不超过64，只允许英文字母、数字、下划线（_）、连接符（-）、英文点（.）的组合。
  --support_source_versions.[N]
    optional    array<string>    body    **参数说明**：支持用于升级此版本包的设备源版本号列表。最多支持20个源版本号。
    **取值范围**：源版本号列表，源版本号只允许字母、数字、下划线（_）、连接符（-）、英文点（.）的组合。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA CreateOtaPackage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA CreateOtaPackage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "61f7e74d036aca5be29e1ed4",
    "custom_info": "更新了XX功能，修复了XXXX问题",
    "description": "package for version V1.0 and V1.1",
    "file_location": {
      "obs_location": {
        "bucket_name": "abc",
        "object_key": "bbb/upgrade.bin",
        "region_name": "cn-north-4",
        "sign": "595124473f866b033dfa1f7e831c8c99a12f6143f392dfa996a819010842c99d",
        "sign_method": "SHA256"
      }
    },
    "module_name": "MCU",
    "package_type": "firmwarePackage",
    "product_id": "5ba24f5ebbe8f56f5a14f605",
    "support_source_versions": [
      {}
    ],
    "version": "V2.0"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA CreateOtaPackage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  package_id
    string    **参数说明**：升级包ID，用于唯一标识一个升级包。由物联网平台分配获得。
    **取值范围**：长度不超过36，只允许字母、数字、连接符（-）的组合。
  app_id
    string    **参数说明**：资源空间ID。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  package_type
    string    **参数说明**：升级包类型。
    **取值范围**：软件包必须设置为：softwarePackage，固件包必须设置为：firmwarePackage。
  product_id
    string    **参数说明**：设备关联的产品ID，用于唯一标识一个产品模型，创建产品后获得。方法请参见 [[创建产品](https://support.huaweicloud.com/api-iothub/iot_06_v5_0050.html)](tag:hws)[[创建产品](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0050.html)](tag:hws_hk)。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  product_name
    string    设备关联的产品名称
  module_name
    string    **参数说明**：OTA模块名称，产品下唯一且不可修改。
    **取值范围**：长度不超过64，号只允许字母、数字、下划线（_）、连接符（-）、英文点（.）的组合。
  version
    string    **参数说明**：升级包版本号。
    **取值范围**：长度不超过256，只允许字母、数字、下划线（_）、连接符（-）、英文点（.）的组合。
  support_source_versions.[N]
    array<string>    **参数说明**：支持用于升级此版本包的设备源版本号列表。最多支持20个源版本号。
    **取值范围**：源版本号列表，源版本号只允许字母、数字、下划线（_）、连接符（-）、英文点（.）的组合。
  description
    string    **参数说明**：用于描述升级包的功能等信息。
    **取值范围**：长度不超过1024。
  custom_info
    string    **参数说明**：推送给设备的自定义信息。添加该升级包完成，并创建升级任务后，物联网平台向设备下发升级通知时，会下发该自定义信息给设备。
    **取值范围**：长度不超过4096。
  create_time
    string    软固件包上传到物联网平台的时间，格式："yyyyMMdd'T'HHmmss'Z'"。
  file_location.obs_location.region_name
    string    **参数说明**：OBS所在区域。您可以从[[地区和终端节点](https://developer.huaweicloud.com/endpoint?OBS)](tag:hws)[[地区和终端节点](https://developer.huaweicloud.com/intl/zh-cn/endpoint?OBS)](tag:hws_hk)中查询服务的终端节点。
    **取值范围**：长度不超过256，只允许字母、数字、连接符（-）的组合。
  file_location.obs_location.bucket_name
    string    **参数说明**：OBS桶名称。
    **取值范围**：长度最小为3，最大为63，只允许小写字母、数字、连接符（-）、英文点（.）的组合。
  file_location.obs_location.object_key
    string    **参数说明**：OBS对象名称(包含文件夹路径)。
    **取值范围**：长度不超过1024。
  file_location.obs_location.sign_method
    string    **参数说明**：
    **取值范围**：只支持SHA256,不携带默认为SHA256。
  file_location.obs_location.sign
    string    **参数说明**：SHA256算法计算出的升级包签名值。添加该升级包完成，并创建升级任务后，物联网平台向设备下发升级通知时，会下发该签名给设备。
    **取值范围**：长度为64，只允许大小写字母a到f、数字的组合。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_id": "61f7e74d036aca5be29e1ed4",
  "create_time": "20230211T121212Z",
  "custom_info": "更新了XX功能，修复了XXXX问题",
  "description": "package for version V1.0 and V1.1",
  "file_location": {
    "obs_location": {
      "bucket_name": "abc",
      "object_key": "bbb/upgrade.bin",
      "region_name": "cn-north-4"
    }
  },
  "package_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
  "package_type": "firmwarePackage",
  "product_id": "5ba24f5ebbe8f56f5a14f605",
  "support_source_versions": [
    "V1.0",
    "V1.1"
  ],
  "version": "V2.0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
