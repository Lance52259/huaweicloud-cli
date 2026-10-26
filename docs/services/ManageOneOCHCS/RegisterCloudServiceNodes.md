# RegisterCloudServiceNodes

注册云服务节点及监控配置,op_service下的用户才能使用该接口

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/mosmservice/v1/services/{{serviceId}}/node-monitors`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --serviceId
    required    string    path    服务id,通过调用“查询云服务”接口获取
  --node-monitors.[N].hostIp
    required    string    body    节点ip地址
  --node-monitors.[N].monitorTemplateId
    required    string    body    监控模板id
  --node-monitors.[N].logConfig
    optional    string    body    日志模板
  --node-monitors.[N].macros.[N].macro
    optional    string    body    变量名
  --node-monitors.[N].macros.[N].value
    optional    string    body    变量值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS RegisterCloudServiceNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS RegisterCloudServiceNodes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "node-monitors": [
      {
        "hostIp": "value",
        "logConfig": "value",
        "macros": [
          {
            "macro": "value",
            "value": "value"
          }
        ],
        "monitorTemplateId": "value"
      }
    ]
  },
  "path": {
    "serviceId": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS RegisterCloudServiceNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "hostIp": "127.0.0.1",
    "monitorTemplateId": "os_template",
    "result": true
  }
]
```

## 常见错误码

该云服务暂无内置错误码数据。
