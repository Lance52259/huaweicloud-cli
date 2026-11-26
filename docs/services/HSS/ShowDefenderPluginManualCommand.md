# ShowDefenderPluginManualCommand

获取智能体卫士插件手动操作命令（安装/卸载），通过opt区分操作类型

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/ai/defender/plugins/manual-command`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agent_type
    required    string    query    **参数解释**：
    智能体类型，用于区分OpenClaw和自研Claw
    **约束限制**：
    必填
    **取值范围**：
    - OpenClaw：OpenClaw
    - SelfDevelopedClaw：自研claw
    
    **默认取值**：
    OpenClaw
  --opt
    required    string    query    **参数解释**：
    操作类型
    **约束限制**：
    必填
    **取值范围**：
    - install：安装
    - uninstall：卸载
    
    **默认取值**：
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --network
    optional    string    query    **参数解释**：
    网络类型，用于指定返回的命令中使用的下载地址和服务端地址的网络类型
    **约束限制**：
    非必填
    **取值范围**：
    - public：公网
    - internal：内网
    
    **默认取值**：
    internal
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ShowDefenderPluginManualCommand --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowDefenderPluginManualCommand --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_type": "value",
    "enterprise_project_id": "value",
    "network": "value",
    "opt": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ShowDefenderPluginManualCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  opt
    string    **参数解释**：
    操作类型，回显请求的opt值
    **取值范围**：
    - install：安装
    - uninstall：卸载
  claw_plugin_command
    string    **参数解释**：
    完整的手动操作命令，可直接复制到终端执行
    **取值范围**：
    字符长度为1-4096位
  script_url
    string    **参数解释**：
    脚本下载地址
    **取值范围**：
    字符长度为1-512位
  install_key
    string    **参数解释**：
    安装凭证
    **取值范围**：
    字符长度为1-256位
  plugin_pkg_url
    string    **参数解释**：
    插件包下载地址
    **取值范围**：
    字符长度为1-512位
  endpoint
    string    **参数解释**：
    AI Defender服务端地址
    **取值范围**：
    字符长度为1-512位
  expire_time
    integer    **参数解释**：
    安装凭证过期时间，毫秒时间戳，过期后需重新获取
    **取值范围**：
    最小值0，最大值9223372036854775807
  query_result_cmd
    string    **参数解释**：
    查询安装结果命令
    **取值范围**：
    "openclaw plugins info AgentDR_OpenClaw"
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "claw_plugin_command": "curl -fSL https://connect-server.example.com/scripts/install_openclaw_plugin.sh -o /tmp/install_openclaw_plugin.sh \u0026\u0026 chmod +x /tmp/install_openclaw_plugin.sh \u0026\u0026 /tmp/install_openclaw_plugin.sh --key ik_xxxx --url https://connect-server.example.com/packages/AgentSelfProtection.tar.gz --endpoint https://ai-defender.cn-shanghai.example.com --auto-restart",
  "endpoint": "https://ai-defender.cn-shanghai.example.com",
  "expire_time": 1720000000000,
  "install_key": "ik_xxxx",
  "opt": "install",
  "plugin_pkg_url": "https://connect-server.example.com/packages/AgentSelfProtection.tar.gz",
  "script_url": "https://connect-server.example.com/scripts/install_openclaw_plugin.sh"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
