# BatchAddOrDeleteTags

该接口用于为指定镜像批量添加/更新、删除标签。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/images/{{image_id}}/tags/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    path    镜像ID。
  --action
    required    string    body    要进行的标签操作，区分大小写。支持create、delete，分别用于批量地创建/更新、删除标签。
  --tags.[N].key
    required    string    body    标签的键
  --tags.[N].value
    required    string    body    标签的值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IMS BatchAddOrDeleteTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS BatchAddOrDeleteTags --skeleton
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
    "image_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IMS BatchAddOrDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
