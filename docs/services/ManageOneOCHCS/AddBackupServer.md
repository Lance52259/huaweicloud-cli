# AddBackupServer

配置备份服务器

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/mounibackupservice/v1/register/bkserver`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --ip
    required    string    body    备份文件所在节点的IP地址
  --port
    required    string    body    备份文件所在节点端口号
  --regionName
    required    string    body    区域名称
  --shareDir
    required    string    body    备份文件根目录
  --tranProtocol
    required    string    body    传输协议类型,SFTP
  --userName
    required    string    body    登录用户名
  --userWord
    required    string    body    登录密码
  --region
    optional    string    body    Global区域标志,值为Global
  --regionId
    optional    string    body    区域id
  --shareDirGlobal
    optional    string    body    备份文件根目录-Global
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS AddBackupServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS AddBackupServer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ip": "value",
    "port": "value",
    "region": "value",
    "regionId": "value",
    "regionName": "value",
    "shareDir": "value",
    "shareDirGlobal": "value",
    "tranProtocol": "value",
    "userName": "value",
    "userWord": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS AddBackupServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resultCode": "success"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
