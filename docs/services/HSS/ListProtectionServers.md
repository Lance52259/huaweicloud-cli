# ListProtectionServers

查询防护服务器列表：查询防护服务器相关数据，包含服务器名称、ip地址、操作系统、服务器组名称、防护策略、防护状态、微服务防护状态、RASP防护状态、RASP攻击数量信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/rasp/servers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_status
    required    string    query    应用防护状态，包含如下2种。
      - closed ：未开启。
      - opened ：防护中。
  --limit
    required    integer    query    每页显示个数
  --offset
    required    integer    query    查询起始点
  --app_type
    optional    string    query    应用类型，包含如下1种。
      - java ：java类型应用防护。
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
  --host_ip
    optional    string    query    云主机私有IP
  --host_name
    optional    string    query    云主机名称
  --os_type
    optional    string    query    操作系统类型，包含如下2种。
    - Linux
    - Windows
```

## 请求示例

1. 执行 `hcloud HSS ListProtectionServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListProtectionServers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_status": "value",
    "app_type": "value",
    "enterprise_project_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value"
  }
}
```

```bash
hcloud HSS ListProtectionServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].host_id
    string    服务器ID
  data_list.[N].agent_id
    string    Agent ID
  data_list.[N].agent_version
    string    Agent版本
  data_list.[N].host_name
    string    服务器名称
  data_list.[N].public_ip
    string    弹性ip地址
  data_list.[N].private_ip
    string    私有ip
  data_list.[N].os_type
    string    **参数解释**:
    策略支持的操作系统
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下：
      - Windows : Windows系统
      - Linux : Linux系统
    **默认取值**:
    不涉及
  data_list.[N].rasp_status
    string    **参数解释**:
    应用防护状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下7种。
    - app_install_processing：防护开启中。
    - app_protected：防护成功。
    - app_install_failed：防护失败（安装失败）。
    - app_not_configure：未防护。
    - app_partially_protected：部分防护。
    - app_all_failed：防护失败。
    - app_uninstall_processing：卸载中。
    **默认取值**:
    不涉及
  data_list.[N].policy_name
    string    防护策略名称
  data_list.[N].is_friendly_user
    boolean    是否为友好用户
  data_list.[N].agent_support_auto_attach
    boolean    agent是否支持动态加载
  data_list.[N].agent_status
    string    **参数解释**:
    Agent状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下6种。
    - installed ：已安装。
    - not_installed ：未安装。
    - online ：在线。
    - offline ：离线。
    - install_failed ：安装失败。
    - installing ：安装中。
    **默认取值**:
    不涉及
  data_list.[N].auto_attach
    boolean    动态加载是否开启
  data_list.[N].protect_status
    string    防护状态 |- agent防护状态，包含如下2种。 - closed ：关闭。 - opened ：开启。
  data_list.[N].group_id
    string    服务器组ID
  data_list.[N].group_name
    string    服务器组名称
  data_list.[N].protect_event_num
    integer    防护事件数
  data_list.[N].rasp_port
    integer    RASP端口号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "06af36ee0874501a2***********bb908fb818a8fdf2e0af487457ebc22",
      "agent_support_auto_attach": true,
      "agent_version": "3.2.17",
      "auto_attach": false,
      "group_id": "d9327506-5282-3017-9077-******",
      "host_id": "d04e7903-0a66-4fde-93e7-*******",
      "host_name": "ecs-******-nacos-test",
      "is_friendly_user": true,
      "os_type": "Linux",
      "policy_name": "默认策略",
      "private_ip": "192.168.0.**",
      "protect_event_num": 0,
      "protect_status": "opened",
      "public_ip": "",
      "rasp_port": 19999,
      "rasp_status": "app_not_configure"
    }
  ],
  "total_num": 9
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
