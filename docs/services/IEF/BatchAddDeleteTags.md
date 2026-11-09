# BatchAddDeleteTags

为指定实例批量添加或删除标签。
一个资源上最多有20个标签。

说明：
- 此接口为幂等接口，创建时如果请求体中存在重复key则报错。
- 创建时不允许设置重复key数据,如果数据库已存在该key，就覆盖value的值。
- 删除时不对标签字符集范围做校验，如果删除的标签不存在，默认处理成功。删除时tags结构体不能缺失，key不能为空，或者空字符串。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --resource_id
    required    string    path    资源ID
  --resource_type
    required    string    path    资源类型
    - ief-edge_node
    - ief-deployment
    - ief-application
    - ief-device
  --action
    required    string    body    操作标识：仅限于create（创建）、delete（删除）
  --tags.[N].key
    optional    string    body    键。最大长度36个unicode字符。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
  --tags.[N].value
    optional    string    body    值。每个值最大长度43个unicode字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEF BatchAddDeleteTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF BatchAddDeleteTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEF BatchAddDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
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
