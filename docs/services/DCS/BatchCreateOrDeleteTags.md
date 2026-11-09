# BatchCreateOrDeleteTags

为指定实例批量添加标签，或批量删除标签。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/dcs/{{instance_id}}/tags/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --action
    required    string    body    操作标识：仅限于create（创建）、delete（删除）。
  --tags.[N].key
    required    string    body    标签键
    - 不能为空。
    - 对于同一资源键值唯一。
    - 长度不超过36个字符。
    - 标签的键必须唯一且输入不能为空。
  --tags.[N].value
    optional    string    body    标签值
    - action为create时必选。action为delete时非必选。
    - 长度不超过43个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DCS BatchCreateOrDeleteTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS BatchCreateOrDeleteTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "create",
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCS BatchCreateOrDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
