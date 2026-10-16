# ListDockerPlugins

查询插件列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/setting/plugins`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    query    **参数解释**：
    插件名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    
    **默认取值**：
    opa-docker-authz
  --above_version
    optional    boolean    query    是否返回比当前版本高的所有版本
  --agent_status
    optional    string    query    **参数解释**：
    客户端状态
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    
    **默认取值**：
    不涉及
  --asset_value
    optional    string    query    **参数解释**：
    资产重要性
    **约束限制**：
    不涉及
    **取值范围**：
    - important：重要资产
    - common：一般资产
    - test：测试资产
    **默认取值**：
    无
  --charging_mode
    optional    string    query    收费模式
  --detect_result
    optional    string    query    **参数解释**：
    检测结果
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    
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
  --group_id
    optional    string    query    服务器组的唯一标识ID
  --group_name
    optional    string    query    服务器组名称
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
  --host_status
    optional    string    query    **参数解释**：
    主机状态
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    
    **默认取值**：
    不涉及
  --ip_addr
    optional    string    query    公网或私网IP
  --label
    optional    string    query    资产标签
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
  --os_type
    optional    string    query    **参数解释**：
    操作系统类型
    **约束限制**：
    不涉及
    **取值范围**：
    - Linux：Linux操作系统。
    - Windows：Windows操作系统。
    
    **默认取值**：
    不涉及
  --outside_host
    optional    boolean    query    **参数解释**：
    是否非华为云
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是。
    - false：否。
    
    **默认取值**：
    false
  --plugin
    optional    string    query    **参数解释**：
    插件类型
    **约束限制**：
    不涉及
    **取值范围**：
    - opa-docker-authz：docker插件。
    
    **默认取值**：
    opa-docker-authz
  --policy_group_id
    optional    string    query    策略组ID
  --policy_group_name
    optional    string    query    策略组名称
  --private_ip
    optional    string    query    **参数解释**:
    服务器私有IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --protect_status
    optional    string    query    防护状态
  --public_ip
    optional    string    query    **参数解释**:
    服务器弹性IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    IPv4格式（长度7-15位）、IPv6格式（长度15-39位）
    **默认取值**:
    无
  --refresh
    optional    boolean    query    **参数解释**：
    是否强制从ECS同步主机
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是。
    - false：否。
    
    **默认取值**：
    false
  --version
    optional    string    query    **参数解释**：
    主机开通的版本
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-256位
    
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListDockerPlugins --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListDockerPlugins --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "above_version": true,
    "agent_status": "value",
    "asset_value": "value",
    "charging_mode": "value",
    "detect_result": "value",
    "enterprise_project_id": "value",
    "group_id": "value",
    "group_name": "value",
    "host_id": "value",
    "host_name": "value",
    "host_status": "value",
    "ip_addr": "value",
    "label": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "os_type": "value",
    "outside_host": true,
    "plugin": "value",
    "policy_group_id": "value",
    "policy_group_name": "value",
    "private_ip": "value",
    "protect_status": "value",
    "public_ip": "value",
    "refresh": true,
    "version": "value"
  }
}
```

```bash
hcloud HSS ListDockerPlugins --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].host_name
    string    服务器名称
  data_list.[N].host_id
    string    服务器ID
  data_list.[N].private_ip
    string    私有IP地址
  data_list.[N].public_ip
    string    公有IP地址
  data_list.[N].os_type
    string    系统类型
  data_list.[N].plugin_name
    string    插件名称
  data_list.[N].plugin_version
    string    插件版本
  data_list.[N].plugin_status
    string    插件状态
  data_list.[N].upgrade_status
    string    插件升级状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "host_id": "08cfa327-b01b-39fa-989c-9842d4e5a4d3",
      "host_name": "Z00840245-TNISN",
      "os_type": "Linux",
      "plugin_name": "xxx",
      "plugin_status": "xx",
      "plugin_version": "xxx",
      "private_ip": "10.112.30.223",
      "public_ip": "192.168.0.135",
      "upgrade_status": "xx"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
