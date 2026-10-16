# InstallAgentsV3

批量安装agentV3。
|SLA项|定义|
|-----|-----|
|请求成功率| ≥99.9%|
|可用性|Tier 1|
|数据一致性|最终一致，不一致时长<1min|
|吞吐量|60次/分钟|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/moautoops/v3/agents/installation`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --targets.[N].credential.ip
    required    string    body    连接到主机使用的IP地址，多IP用";"分割，优先使用mgmtIp。
  --targets.[N].credential.port
    required    integer    body    连接到主机使用的端口。
  --targets.[N].credential.protocol
    required    string    body    安全协议。可取值为：
    * SSH2 （SSH连接协议）
    * CredSSP （WinRM连接协议）
    * Negotiate （WinRM连接协议）
  --targets.[N].id
    required    string    body    设备的resId。
  --targets.[N].useSystemPython
    required    boolean    body    是否使用系统默认python。
  --targets.[N].credential.adminPwd
    optional    string    body    管理员密码，使用WinRM协议时此字段必填。
  --targets.[N].credential.adminUser
    optional    string    body    管理员账号，使用WinRM协议时此字段必填。
  --targets.[N].credential.loginPwd
    optional    string    body    登录密码，使用SSH2协议时此字段必填。
  --targets.[N].credential.loginUser
    optional    string    body    登录账号，使用SSH2协议时此字段必填。
  --targets.[N].credential.rootPwd
    optional    string    body    root账户密码，使用SSH2协议时此字段必填。
  --targets.[N].credential.suCommand
    optional    string    body    切root用户的命令，使用SSH2协议时此字段必填，可选值：
    * auto （自动配置）
    * su - root
    * sudo su - root
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS InstallAgentsV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS InstallAgentsV3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "targets": [
      {
        "credential": {
          "adminPwd": "value",
          "adminUser": "value",
          "ip": "value",
          "loginPwd": "value",
          "loginUser": "value",
          "port": 1,
          "protocol": "value",
          "rootPwd": "value",
          "suCommand": "value"
        },
        "id": "value",
        "useSystemPython": true
      }
    ]
  }
}
```

```bash
hcloud ManageOneOCHCS InstallAgentsV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "targets": [
    {
      "id": "1F661798DB8934DD98EFBDBD63000B25",
      "message": "",
      "success": true
    },
    {
      "id": "1F661798DB8934DD98EFBDBD63000B26",
      "message": "",
      "success": true
    },
    {
      "id": "1F661798DB8934DD98EFBDBD63000B27",
      "message": "Connection refused. The winrm service is not available, or winrm is not available.",
      "success": false
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
