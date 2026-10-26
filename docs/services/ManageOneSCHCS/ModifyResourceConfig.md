# ModifyResourceConfig

变更应用资源配置信息。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/application/v3.0/applications/resource-config`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言信息。
  --cmdb_url
    required    string    body    cmdb接口URL。
  --extend_params
    required    string    body    扩展信息。
  --order
    required    integer    body    页签顺序，默认为0。
  --params
    required    string    body    配置信息。
  --resource_type
    required    string    body    资源类型（用户想要在应用增加的资源类型，如CLOUD_VOLUME）。
  --show
    required    boolean    body    是否展示。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ModifyResourceConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyResourceConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cmdb_url": "value",
    "extend_params": "value",
    "order": 1,
    "params": "value",
    "resource_type": "value",
    "show": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ModifyResourceConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
