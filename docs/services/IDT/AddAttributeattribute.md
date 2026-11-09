# AddAttributeattribute

根据对象入参添加属性

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/TypeDefinition/attribute/add`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --applicationId
    optional    string    body    应用ID
  --params.attrIds.[N]
    optional    array<integer>    body    属性定义ID列表
  --params.attrNames.[N]
    optional    array<string>    body    属性定义名称列表
  --params.holderId
    optional    string    body    数据实体版本ID
  --params.modelNameEn
    optional    string    body    数据实体名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT AddAttributeattribute --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT AddAttributeattribute --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": {
      "attrIds": [
        {}
      ],
      "attrNames": [
        {}
      ],
      "holderId": "string",
      "modelNameEn": "string"
    }
  },
  "path": {
    "appName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IDT AddAttributeattribute --cli-profile=profileName --cli-jsonInput=request.json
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
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
