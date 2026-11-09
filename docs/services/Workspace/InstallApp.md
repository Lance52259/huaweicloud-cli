# InstallApp

自动安装应用(应用需支持静默安装或者解压安装)。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/app-center/apps/{{app_id}}/actions/auto-install`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    应用ID。
  --install_command
    optional    string    body    安装命令(静默安装命令)。
    例: ${FILE_PATH} /S
    预定义变量将采用以下值:
    ${FILE_PATH}: 应用安装包在桌面本地的存储路径。
  --uninstall_command
    optional    string    body    卸载命令(静默卸载命令)。
    例: msiexec /uninstall ${FILE_PATH} /quiet。
    预定义变量将采用以下值:
    ${FILE_PATH}: 应用安装包在桌面本地的存储路径。
  --users.[N].account
    optional    string    body    账户，账户的格式必须为:账户(组)的形式。
  --users.[N].account_type
    optional    string    body    账户类型：
    * 'SIMPLE' - 普通用户
    * 'USER_GROUP' - 用户组
  --users.[N].domain
    optional    string    body    域名(用户组必填，不填时使用默认值 local.com)。
  --users.[N].platform_type
    optional    string    body    平台类型：
    * `AD` - AD域
    * `LOCAL` - LiteAs
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace InstallApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace InstallApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "install_command": "${FILE_PATH} /S",
    "uninstall_command": "msiexec /uninstall ${FILE_PATH} /quiet",
    "users": [
      {
        "account": "zhangsan******@test.com",
        "account_type": "SIMPLE",
        "domain": "siv.**.huawei.com",
        "platform_type": "AD"
      }
    ]
  },
  "path": {
    "app_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace InstallApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
