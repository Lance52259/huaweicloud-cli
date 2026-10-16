# AddBackupServer

配置备份服务器

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/mounibackupservice/v1/register/bkserver`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneOCHCS AddBackupServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS AddBackupServer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneOCHCS AddBackupServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resultCode": "success"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
