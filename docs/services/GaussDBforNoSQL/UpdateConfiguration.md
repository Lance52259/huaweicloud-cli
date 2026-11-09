# UpdateConfiguration

修改参数模板参数。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/configurations/{{config_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_id
    required    string    path    参数模板ID。
  --description
    optional    string    body    参数模板描述。最长256个字符，不支持!<>=&"'特殊字符。默认为空。
  --name
    optional    string    body    参数模板名称。最长64个字符，只允许大写字母、小写字母、数字和特殊字符中划线、下划线和点。
  --values.{*}
    optional    string    body    参数值对象，用户基于默认参数模板自定义的参数值。为空时不修改参数值。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforNoSQL UpdateConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL UpdateConfiguration --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "name": "string",
    "values": {
      "{*}": "value"
    }
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforNoSQL UpdateConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
