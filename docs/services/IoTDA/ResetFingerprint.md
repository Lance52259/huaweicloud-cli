# ResetFingerprint

应用服务器可调用此接口重置设备指纹。携带指定设备指纹时将之重置为指定值；不携带时将之置空，后续设备第一次接入时，该设备指纹的值将设置为第一次接入时的证书指纹。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/devices/{{device_id}}/reset-fingerprint`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID
  --device_id
    required    string    path    **参数说明**：设备ID，用于唯一标识一个设备。在注册设备时直接指定，或者由物联网平台分配获得。由物联网平台分配时，生成规则为"product_id" + "_" + "node_id"拼接而成。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --fingerprint
    optional    string    body    **参数说明**：设备指纹。设置该字段时平台将设备指纹重置为指定值；不携带时将之置空，后续设备第一次接入时，该设备指纹的值将设置为第一次接入时的证书指纹。
    **取值范围**：长度为40的十六进制字符串或者长度为64的十六进制字符串。
  --fingerprint_type
    optional    string    body    **参数说明**：重置设备证书指纹的的类型。
    **取值范围**：
    - PRIMARY：重置主指纹。设备证书鉴权优先使用的指纹，当设备接入物联网平台时，平台将优先使用主指纹进行校验。
    - SECONDARY：重置辅指纹。设备的备用指纹，当主指纹校验不通过时，会启用辅指纹校验，辅指纹与主指纹有相同的效力。
  --force_disconnect
    optional    boolean    body    **参数说明**：是否强制断开设备的连接，当前仅限长连接。默认值false。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA ResetFingerprint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ResetFingerprint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "fingerprint": "dc0f1016f495157344ac5f1296335cff725ef22f",
    "fingerprint_type": "PRIMARY",
    "force_disconnect": false
  },
  "path": {
    "device_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA ResetFingerprint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  device_id
    string    设备ID，用于唯一标识一个设备。在注册设备时直接指定，或者由物联网平台分配获得。由物联网平台分配时，生成规则为"product_id" + "_" + "node_id"拼接而成。
  fingerprint
    string    设备指纹。
  fingerprint_type
    string    **参数说明**：重置设备证书指纹的的类型。
    **取值范围**：
    - PRIMARY：重置主指纹。
    - SECONDARY：重置辅指纹。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "device_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "fingerprint": "dc0f****f22f"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
