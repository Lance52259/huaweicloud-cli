# CheckUniqueFolder

根据对象的唯一键校验唯一性

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/Folder/checkUnique`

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
  --params.id
    optional    integer    body    更新文件夹ID
  --params.key
    optional    string    body    字段名
  --params.parentNode.clazz
    optional    string    body    类名称
  --params.parentNode.id
    optional    integer    body    ID
  --params.value
    optional    string    body    值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT CheckUniqueFolder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT CheckUniqueFolder --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": {
      "id": 0,
      "key": "string",
      "parentNode": {
        "clazz": "string",
        "id": 0
      },
      "value": "string"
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
hcloud IDT CheckUniqueFolder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    boolean    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
true
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
