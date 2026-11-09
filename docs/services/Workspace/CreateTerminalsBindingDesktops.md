# CreateTerminalsBindingDesktops

增加终端与桌面绑定配置。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/terminals/binding-desktops`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bind_list.[N].description
    optional    string    body    描述。
  --bind_list.[N].desktop_name
    optional    string    body    桌面名称，用于批量导入。
  --bind_list.[N].line
    optional    integer    body    行号,用于批量导入。
  --bind_list.[N].mac
    optional    string    body    终端mac地址。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CreateTerminalsBindingDesktops --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateTerminalsBindingDesktops --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bind_list": [
      {
        "description": "description",
        "desktop_name": "DESKTOP_NAME",
        "line": 0,
        "mac": "AA-BB-CC-DD-EE-FF"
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
hcloud Workspace CreateTerminalsBindingDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "bind_result_list": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
