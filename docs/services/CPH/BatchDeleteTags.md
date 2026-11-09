# BatchDeleteTags

批量删除标签。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST 01 /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源ID。
  --resource_type
    required    string    path    资源类型。
    
    - cph-server，云手机服务器
    [- elastic-cloud-phone, 弹性云手机实例](tag:hws_test)
  --action
    required    string    body    操作标识。
    - delete：删除
  --tags.[N].key
    required    string    body    键。
    
    - 最大长度127个unicode字符。         
    - 不能为空，可以包含任意语种字母、数字、空格和_.：=+-@，不能以_sys_开头。
    [- 弹性云手机不包含等号（=）。](tag:hws_test)
  --tags.[N].value
    required    string    body    值列表。
    
    - 每个值最大长度255个unicode字符。
    - 不能为空，可以包含任意语种字母、数字、空格和_.：=+-@，但首尾不能含有空格。
    [- 弹性云手机不包含等号（=）。](tag:hws_test)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CPH BatchDeleteTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH BatchDeleteTags --skeleton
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
hcloud CPH BatchDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
