# BatchAddOrRemoveResourceInstance

为指定Endpoint Service或Endpoint批量添加或删除标签。
 - 一个资源上最多有10个标签。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源ID，Endpoint Service ID或Endpoint ID。
  --resource_type
    required    string    path    资源类型。
     - endpoint_service：终端节点服务
     - endpoint：终端节点
  --action
    required    string    body    操作标识：仅限于
    create（创建）
    delete（删除）
  --tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。
    key需要满足标签字符集规范。
  --tags.[N].value
    optional    string    body    值。action为create时必选，每个值最大长度255个unicode字符， 删除时如果value有值按照key/value删除， 如果value没值，则按照key删除。 value需要满足标签字符集规范。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPCEP BatchAddOrRemoveResourceInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP BatchAddOrRemoveResourceInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "create",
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
hcloud VPCEP BatchAddOrRemoveResourceInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
