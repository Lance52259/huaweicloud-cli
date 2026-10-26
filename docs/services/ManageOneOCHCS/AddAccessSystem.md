# AddAccessSystem

备份注册

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/mounibackupservice/v1/access`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --backupType.[N]
    required    array<string>    body    支持的备份类型,["full","increment"]
  --ip
    required    string    body    接入系统访问IP地址
  --port
    required    string    body    接入系统访问端口号
  --region
    required    string    body    区域名称
  --systemType
    required    string    body    接入系统名称
  --tranProtocal.[N]
    required    array<string>    body    支持的传输协议,["SFTP"]
  --actionJson.backupaction
    optional    string    body    下发备份任务url
  --actionJson.backuppolicy
    optional    string    body    备份策略操作url
  --actionJson.bkserver
    optional    string    body    备份服务器操作url
  --actionJson.connection
    optional    string    body    检验联通性url
  --actionJson.subsystem
    optional    string    body    查询子系统url
  --actionJson.taskstatus
    optional    string    body    查询任务状态url
  --regionId
    optional    string    body    区域id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS AddAccessSystem --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS AddAccessSystem --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "actionJson": {
      "backupaction": "value",
      "backuppolicy": "value",
      "bkserver": "value",
      "connection": "value",
      "subsystem": "value",
      "taskstatus": "value"
    },
    "backupType": [
      {}
    ],
    "ip": "value",
    "port": "value",
    "region": "value",
    "regionId": "value",
    "systemType": "value",
    "tranProtocal": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS AddAccessSystem --cli-profile=profileName --cli-jsonInput=request.json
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
