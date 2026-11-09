# CreateOtaModule

用户可调用此接口创建产品的OTA模块,同一产品下最多自定义10个OTA模块。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/ota-upgrades/modules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0079.html#section1)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    **参数说明**：Sp用户Token。通过调用IoBPS服务获取SP用户Token。
  --Stage-Auth-Token
    optional    string    header    **参数说明**：Stage用户的Token, 仅提供给IoStage服务使用。
  --app_id
    required    string    body    **参数说明**：资源空间ID。存在多资源空间的用户需要使用该接口时，建议携带该参数指定创建的升级包归属到哪个资源空间下。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --module_name
    required    string    body    **参数说明**：OTA模块名称，产品下唯一且不可修改。
    **取值范围**：长度不超过64，只允许英文字母、数字、下划线（_）、连接符（-）、英文点（.）的组合。
  --product_id
    required    string    body    **参数说明**：设备关联的产品ID，用于唯一标识一个产品模型，创建产品后获得。方法请参见 [[创建产品](https://support.huaweicloud.com/api-iothub/iot_06_v5_0050.html)](tag:hws)[[创建产品](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0050.html)](tag:hws_hk)。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --alias_name
    optional    string    body    **参数说明**：OTA模块别名。
    **取值范围**：长度不超过64，只允许中文、英文字母、数字、下划线（_）、连接符（-）、英文点（.）的组合。
  --description
    optional    string    body    **参数说明**：用于描述模块的功能等信息。
    **取值范围**：长度不超过1024。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA CreateOtaModule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA CreateOtaModule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alias_name": "微控制单元",
    "app_id": "61f7e74d036aca5be29e1ed4",
    "description": "微控制单元固件模块",
    "module_name": "MCU",
    "product_id": "5ba24f5ebbe8f56f5a14f605"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA CreateOtaModule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  module_id
    string    OTA模块ID
  app_id
    string    资源空间ID
  product_id
    string    OTA模块关联的产品ID
  product_name
    string    OTA模块关联的产品名称
  module_name
    string    OTA模块名称。
  alias_name
    string    OTA模块别名
  description
    string    用于描述模块的功能等信息
  create_time
    string    创建OTA模块的时间，格式："yyyyMMdd'T'HHmmss'Z'"。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "alias_name": "微控制单元",
  "app_id": "61f7e74d036aca5be29e1ed4",
  "create_time": "20230211T121212Z",
  "description": "微控制单元固件模块",
  "module_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
  "module_name": "MCU",
  "product_id": "5ba24f5ebbe8f56f5a14f605",
  "product_name": "Thermometer"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
