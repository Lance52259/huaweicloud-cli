# TagDevice

应用服务器可调用此接口为指定资源绑定标签。当前支持标签的资源有Device(设备)。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/tags/bind-resource`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID
  --resource_id
    required    string    body    **参数说明**：要绑定标签的资源id。例如，资源类型为device，那么对应的资源id就是device_id。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --resource_type
    required    string    body    **参数说明**：要绑定标签的资源类型。
    **取值范围**：
    - device：设备。
  --tags.[N].tag_key
    required    string    body    **参数说明**：标签键，在同一资源下标签键唯一。绑定资源时，如果设置的键已存在，则将覆盖之前的标签值。如果设置的键值不存在，则新增标签。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_.-等字符的组合。
  --tags.[N].tag_value
    optional    string    body    **参数说明**：标签值。
    **取值范围**：长度不超过128，只允许中文、字母、数字、以及_.-等字符的组合。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA TagDevice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA TagDevice --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "resource_id": "d4922d8a",
    "resource_type": "device",
    "tags": [
      {
        "tag_key": "testTagName",
        "tag_value": "testTagValue"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA TagDevice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
