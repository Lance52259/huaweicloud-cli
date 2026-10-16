# BatchImportAgent

该接口用于下发批量安装UniAgent任务。

- 云服务：AOM（AOM）
- 接口版本：v4
- 请求方式：`POST /v1/{{project_id}}/uniagent-console/mainview/batch-import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    required    string    header    region id，例如：cn-north-7
  --agent_import_param_list.[N].account
    required    string    body    机器ssh账号。
  --agent_import_param_list.[N].inner_ip
    required    string    body    机器IP。
  --agent_import_param_list.[N].os_type
    required    string    body    机器操作系统类型。
  --agent_import_param_list.[N].password
    required    string    body    机器登录密码。
  --agent_import_param_list.[N].port
    required    integer    body    机器登录端口，默认22。
  --installer_agent_id
    required    string    body    安装机（代理机）的agent ID。
  --proxy_region_id
    required    integer    body    代理区域ID：
    - 直连接入填0。
    - 代理接入填实际代理区域ID。
  --public_net_flag
    required    boolean    body    是否公网接入：
    - true：公网接入设置。
    - false：代理接入设置。
  --version
    required    string    body    待安装的UniAgent版本号。
  --agent_import_param_list.[N].agent_id
    optional    string    body    agent唯一值，重复导入时需要传递。
  --agent_import_param_list.[N].coc_cmdb_id
    optional    string    body    外来唯一标识，COC用。
  --agent_import_param_list.[N].vpc_id
    optional    string    body    机器所属VPC ID。
  --icagent_install_flag
    optional    boolean    body    是否需要安装ICAgent插件：
    - true：安装ICAgent插件。默认安装最新版本的ICAgent插件。
    - false：不安装ICAgent插件。
  --plugin_install_base_param.domain_ak
    optional    string    body    IAM账号AK，选填。.
  --plugin_install_base_param.domain_sk
    optional    string    body    IAM账号SK，选填。
  --plugin_install_base_param.install_version
    optional    string    body    指定安装的ICAgent版本。
```

## 请求示例

1. 执行 `hcloud AOM BatchImportAgent/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM BatchImportAgent/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agent_import_param_list": [
      {
        "account": "value",
        "agent_id": "value",
        "coc_cmdb_id": "value",
        "inner_ip": "value",
        "os_type": "value",
        "password": "value",
        "port": 1,
        "vpc_id": "value"
      }
    ],
    "icagent_install_flag": true,
    "installer_agent_id": "value",
    "plugin_install_base_param": {
      "domain_ak": "value",
      "domain_sk": "value",
      "install_version": "value"
    },
    "proxy_region_id": 1,
    "public_net_flag": true,
    "version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AOM BatchImportAgent/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  state
    boolean    执行状态：
    - true：成功下发任务。
    - false：失败下发任务。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "state": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.32000003",
  "error_msg": "Invalid parameter."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AOM.32000002",
  "error_msg": "No permission."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
