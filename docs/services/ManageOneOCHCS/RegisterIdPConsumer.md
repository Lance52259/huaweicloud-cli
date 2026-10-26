# RegisterIdPConsumer

登记/注销身份提供商使用者。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/mo/api/moauth/v1/idps/{name}/registry"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /mo/api/moauth/v1/idps/{{name}}/registry`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    path    身份提供源名称
  --eventEnable
    optional    string    body    是否发布IDP登记事件。
  --register
    optional    string    body    注册/注销。
  --subjectId
    optional    string    body    使用者id。
  --subjectSequence
    optional    string    body    使用者序号。
  --subjectType
    optional    string    body    使用者类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS RegisterIdPConsumer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS RegisterIdPConsumer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "eventEnable": "value",
    "register": "value",
    "subjectId": "value",
    "subjectSequence": "value",
    "subjectType": "value"
  },
  "path": {
    "name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS RegisterIdPConsumer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
