# CreateIdP

删除身份提供商信息。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/mo/api/moauth/v1/idps/{name}"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /mo/api/moauth/v1/idps/{{name}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    path    身份提供源名称
  --description
    optional    string    body    描述。
  --expandParam.idpScope
    optional    string    body    管理侧或者租户侧，枚举值为tenant（租户侧），management（管理侧）。
  --expandParam.isDefaultRedirect
    optional    boolean    body    是否默认跳转。
  --parameters
    optional    string    body    参数。
  --policies
    optional    string    body    策略。
  --protocol
    optional    string    body    协议。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS CreateIdP --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS CreateIdP --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "value",
    "expandParam": {
      "idpScope": "value",
      "isDefaultRedirect": true
    },
    "parameters": "value",
    "policies": "value",
    "protocol": "value"
  },
  "path": {
    "name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS CreateIdP --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
