# InstallAgents

批量安装Agent

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/application/v3.0/applications/{{application_id}}/agents/install`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言信息
  --application_id
    required    string    path    应用ID
  --adminPwd
    required    string    body    管理员密码
  --port
    required    string    body    连接端口号
  --loginName
    optional    string    body    登录账号
  --loginPwd
    optional    string    body    登录密码
  --resources.[N].bms_id
    optional    string    body    裸金属服务器id(弹性云服务器id或裸金属服务器id仅传一个)
  --resources.[N].ecs_id
    optional    string    body    弹性云服务器id(弹性云服务器id或裸金属服务器id仅传一个)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS InstallAgents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS InstallAgents --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "adminPwd": "value",
    "loginName": "value",
    "loginPwd": "value",
    "port": "value",
    "resources": [
      {
        "bms_id": "value",
        "ecs_id": "value"
      }
    ]
  },
  "path": {
    "application_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS InstallAgents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务暂无内置错误码数据。
