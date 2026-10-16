# ListPluginStatus

查询插件应用列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/plugins/attachments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --plugin_code
    required    string    query    **参数解释**：
    插件编码
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --agent_status
    optional    string    query    **参数解释**：
    agent状态
    **约束限制**:
    不涉及
    **取值范围**:
    -not_installed：未安装
    -online：在线
    -offline：离线
    -install_failed：安装失败
    -installing：安装中
    
    **默认取值**:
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
  --host_ids
    optional    array<string>    query    **参数解释**：
    服务器ID列表
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**：
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --host_status
    optional    array<string>    query    **参数解释**：
    服务器状态
    **约束限制**:
    不涉及
    **取值范围**:
    - ACTIVE：正在运行
    - BUILDING：创建中
    - ERROR：故障
    - SHUTOFF：关机
    
    **默认取值**:
    不涉及
  --host_type
    optional    string    query    **参数解释**：
    服务器类型
    **约束限制**:
    不涉及
    **取值范围**:
    - host：非容器主机
    - container：容器主机
    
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
  --os_arch
    optional    string    query    **参数解释**：
    系统架构
    **约束限制**:
    不涉及
    **取值范围**:
    - x86_64：X86架构
    - arm：ARM架构
    
    **默认取值**:
    不涉及
  --os_type
    optional    string    query    **参数解释**：
    主机操作系统
    **约束限制**:
    不涉及
    **取值范围**:
    - linux：Linux操作系统
    - Windows：windows操作系统
    
    **默认取值**:
    不涉及
  --plugin_status
    optional    string    query    **参数解释**：
    插件状态
    **约束限制**:
    不涉及
    **取值范围**:
    - not_installed：未安装
    - installing：安装中
    - install_fail：安装失败
    - starting：启动中
    - running：运行中
    - start_fail：启动失败
    - offline：离线
    - stopping：停止中
    - stopped：已停止
    - updating：更新中
    - update_fail：更新失败
    - uninstalling：卸载中
    - uninstall_fail：卸载失败
    
    **默认取值**:
    不涉及
  --plugin_version
    optional    string    query    **参数解释**：
    插件版本
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListPluginStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListPluginStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_status": "value",
    "enterprise_project_id": "value",
    "host_ids": [
      "value1"
    ],
    "host_name": "value",
    "host_status": [
      "value1"
    ],
    "host_type": "value",
    "limit": 1,
    "offset": 1,
    "os_arch": "value",
    "os_type": "value",
    "plugin_code": "value",
    "plugin_status": "value",
    "plugin_version": "value"
  }
}
```

```bash
hcloud HSS ListPluginStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**：
    总数
    **取值范围**:
    不涉及
  data_list.[N].host_id
    string    **参数解释**:
    服务器ID
    **取值范围**:
    字符长度1-128
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].host_type
    string    **参数解释**:
    服务器类型
    **取值范围**:
    - host：非容器主机
    - container：容器主机
  data_list.[N].private_ip
    string    **参数解释**:
    服务器私网IP地址
    **取值范围**:
    字符长度0-128
  data_list.[N].public_ip
    string    **参数解释**:
    服务器公网IP地址
    **取值范围**:
    字符长度0-128
  data_list.[N].host_status
    string    **参数解释**:
    服务器状态
    **取值范围**:
    - ACTIVE：正在运行
    - BUILDING：创建中
    - ERROR：故障
    - SHUTOFF：关机
  data_list.[N].agent_status
    string    **参数解释**:
    Agent状态
    **取值范围**:
    - not_installed：未安装
    - online：在线
    - offline：离线
    - install_failed：安装失败
    - installing：安装中
  data_list.[N].agent_version
    string    **参数解释**：
    agent版本
    **取值范围**：
    字符长度0-32位
  data_list.[N].asset_value
    string    **参数解释**:
    服务器的资产重要性
    **取值范围**:
    - important：重要资产
    - common：一般资产
    - test：测试资产
  data_list.[N].os_type
    string    **参数解释**:
    操作系统类型
    **取值范围**:
    - linux：Linux操作系统
    - windows：windows操作系统
  data_list.[N].os_arch
    string    **参数解释**:
    系统架构
    **取值范围**:
    - x86_64：X86架构
    - arm：ARM架构
  data_list.[N].os_name
    string    **参数解释**:
    系统名称
    **取值范围**:
    不涉及
  data_list.[N].os_version
    string    **参数解释**:
    操作系统类型
    **取值范围**:
    - linux：Linux操作系统
    - windows：windows操作系统 系统版本
  data_list.[N].plugin_status
    string    **参数解释**:
    插件状态
    **取值范围**:
    - not_installed：未安装
    - installing：安装中
    - install_fail：安装失败
    - starting：启动中
    - running：运行中
    - start_fail：启动失败
    - offline：离线
    - stopping：停止中
    - stopped：已停止
    - updating：更新中
    - update_fail：更新失败
    - uninstalling：卸载中
    - uninstall_fail：卸载失败
  data_list.[N].plugin_version
    string    **参数解释**:
    插件版本
    **取值范围**:
    不涉及
  data_list.[N].status_detail
    string    **参数解释**:
    插件操作失败原因，包括安装失败、启动失败、离线、停止失败、更新失败以及卸载失败
    **取值范围**:
    不涉及
  data_list.[N].install_progress
    string    **参数解释**:
    插件安装进度，百分比
    **取值范围**:
    0-99
  data_list.[N].remaining_time
    string    **参数解释**:
    插件剩余安装时间，单位分钟
    **取值范围**:
    不涉及
  data_list.[N].protect_status
    string    **参数解释**:
    主机防护状态
    **取值范围**:
    - closed：未开启
    - opened：防护中
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_status": "online",
      "agent_version": "1.0.0",
      "asset_value": "common",
      "host_id": "5f69af31-bfdc-40b3-8c64-xxx",
      "host_name": "test",
      "host_status": "ACTIVE",
      "host_type": "host",
      "os_arch": "x86_64",
      "os_name": "CentOS",
      "os_type": "Linux",
      "os_version": "7",
      "plugin_status": "not_installed",
      "private_ip": "1.1.1.1",
      "protect_status": "opened",
      "public_ip": ""
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
