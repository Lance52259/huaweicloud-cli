# InstallAgents

批量安装Agent

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/application/v3.0/applications/{{application_id}}/agents/install`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneSCHCS InstallAgents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS InstallAgents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneSCHCS InstallAgents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务暂无内置错误码数据。
