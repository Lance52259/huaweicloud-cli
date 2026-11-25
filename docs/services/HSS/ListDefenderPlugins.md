# ListDefenderPlugins

查询智能体卫士插件列表

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/ai/defender/plugins`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agent_status
    optional    string    query    **参数解释**：
    Agent状态
    **约束限制**:
    不涉及
    **取值范围**：
    - installed：已安装
    - not_installed：未安装
    - online：在线
    - offline：离线
    - install_failed：安装失败
    - installing：安装中
    
    **默认取值**:
    不涉及
  --defender_status
    optional    string    query    **参数解释**：
    智能体卫士插件状态过滤
    **约束限制**：
    不涉及
    **取值范围**：
    - not_installed：未安装
    - install_failed：安装失败
    - online：在线
    - offline：离线
    - installing：安装中
    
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
  --host_id
    optional    string    query    **参数解释**:
    服务器的唯一标识ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --private_ip
    optional    string    query    **参数解释**:
    服务器私有IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --public_ip
    optional    string    query    **参数解释**:
    服务器弹性IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    IPv4格式（长度7-15位）、IPv6格式（长度15-39位）
    **默认取值**:
    无
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListDefenderPlugins --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListDefenderPlugins --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_status": "value",
    "defender_status": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListDefenderPlugins --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**：
    总记录数
    **取值范围**：
    最小值0，最大值2000000
  data_list.[N].instance_id
    string    **参数解释**：
    实例ID
    **取值范围**：
    字符长度为1-128位
  data_list.[N].instance_name
    string    **参数解释**：
    实例名称，即智能体应用名称
    **取值范围**：
    字符长度为1-128位
  data_list.[N].instance_version
    string    **参数解释**：
    实例版本号，即智能体应用版本号
    **取值范围**：
    字符长度为1-64位
  data_list.[N].instance_port
    integer    **参数解释**：
    实例端口，即智能体应用监听端口
    **取值范围**：
    最小值0，最大值65535
  data_list.[N].agent_app_type
    string    **参数解释**：
    智能体应用类型
    **取值范围**：
    - openclaw：OpenClaw
  data_list.[N].agent_runtime_env
    string    **参数解释**：
    智能体运行环境
    **取值范围**：
    - ECS
    - CCE
  data_list.[N].cluster_id
    string    **参数解释**：
    集群ID，仅agent_runtime_env为CCE时返回
    **取值范围**：
    字符长度为1-128位
  data_list.[N].cluster_type
    string    **参数解释**：
    集群类型
    **取值范围**：
    - CCE：云容器引擎
  data_list.[N].cluster_name
    string    **参数解释**：
    集群名称，仅agent_runtime_env为CCE时返回
    **取值范围**：
    字符长度为1-256位
  data_list.[N].host_name
    string    **参数解释**：
    服务器名称
    **取值范围**：
    字符长度为1-256位
  data_list.[N].public_ip
    string    **参数解释**：
    服务器公网IP地址
    **取值范围**：
    字符长度为1-128位
  data_list.[N].private_ip
    string    **参数解释**：
    服务器私有IP地址
    **取值范围**：
    字符长度为1-128位
  data_list.[N].host_status
    string    **参数解释**：
    服务器状态
    **取值范围**：
    - ACTIVE：运行中
    - SHUTOFF：已关机
    - BUILD：创建中
    - ERROR：异常
    - DELETED：已删除
    - REBOOT：重启中
  data_list.[N].host_id
    string    **参数解释**：
    服务器ID
    **取值范围**：
    字符长度为1-128位
  data_list.[N].os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux
    - Windows
  data_list.[N].os_name
    string    **参数解释**：
    操作系统名称
    **取值范围**：
    - EulerOS 2.9
    - CentOS 7.9
    - Ubuntu 20.04
    - 其他操作系统名称
  data_list.[N].os_version
    string    **参数解释**：
    操作系统版本号
    **取值范围**：
    字符长度为1-64位
  data_list.[N].kernel_version
    string    **参数解释**：
    操作系统内核版本号
    **取值范围**：
    字符长度为1-128位
  data_list.[N].agent_status
    string    **参数解释**：
    Agent状态
    **取值范围**：
    - online：在线
    - offline：离线
    - not_installed：未安装
    - install_failed：安装失败
    - installing：安装中
  data_list.[N].defender_status
    string    **参数解释**：
    智能体卫士插件状态
    **取值范围**：
    - not_installed：未安装
    - install_failed：安装失败
    - online：在线
    - offline：离线
    - installing：安装中
  data_list.[N].failed_reason
    string    **参数解释**：
    安装或卸载失败原因，仅defender_status为install_failed时返回
    **取值范围**：
    字符长度为0-1024位
  data_list.[N].container_id
    string    **参数解释**：
    容器实例ID
    **取值范围**：
    字符长度0-128位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_app_type": "openclaw",
      "agent_runtime_env": "ECS",
      "agent_status": "online",
      "defender_status": "online",
      "failed_reason": null,
      "host_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "host_name": "ecs-openclaw-001",
      "host_status": "ACTIVE",
      "instance_name": "my-agent-01",
      "instance_port": 8080,
      "instance_version": "1.2.0",
      "kernel_version": "4.18.0-147.5.10",
      "os_name": "EulerOS 2.9",
      "os_type": "Linux",
      "os_version": 2.9,
      "private_ip": "192.168.1.100",
      "public_ip": "139.9.100.50"
    }
  ],
  "total_num": 5
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
