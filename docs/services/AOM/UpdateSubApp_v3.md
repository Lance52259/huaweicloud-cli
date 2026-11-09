# UpdateSubApp

该接口用于修改子应用。

- 云服务：AOM（AOM）
- 接口版本：v3
- 请求方式：`PUT /v1/sub-applications/{{sub_app_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --sub_app_id
    required    string    path    子应用id
  --name
    required    string    body    子应用唯一标识
  --description
    optional    string    body    子应用描述
  --display_name
    optional    string    body    子应用节点显示名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AOM UpdateSubApp/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM UpdateSubApp/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "display_name": "string",
    "name": "string"
  },
  "path": {
    "sub_app_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AOM UpdateSubApp/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
