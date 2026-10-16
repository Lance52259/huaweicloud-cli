# ListAntiVirusHost

查询病毒查杀可选服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/antivirus/host-management/hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    必填
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    0
  --scan_type
    required    string    query    任务类型，包含如下:
      - quick ：快速扫描
      - full : 全盘扫描
      - custom : 自定义扫描
  --start_type
    required    string    query    启动类型，包含如下:
      - now ：立即启动
      - period : 周期启动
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
    optional    string    query    **参数解释**:
    服务器组的唯一标识ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --host_id
    optional    string    query    **参数解释**:
    服务器ID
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
  --next_start_time
    optional    integer    query    下次启动时间，毫秒
  --policy_id
    optional    string    query    策略ID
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

1. 执行 `hcloud HSS ListAntiVirusHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAntiVirusHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "group_id": "value",
    "host_id": "value",
    "host_name": "value",
    "limit": 1,
    "next_start_time": 1,
    "offset": 1,
    "policy_id": "value",
    "private_ip": "value",
    "public_ip": "value",
    "scan_type": "value",
    "start_type": "value"
  }
}
```

```bash
hcloud HSS ListAntiVirusHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].public_ip
    string    **参数解释**：
    弹性公网IP地址
    **取值范围**：
    字符长度1-256位，支持IPv4或IPv6格式（IPv4长度7-15位，IPv6长度15-39位）
  data_list.[N].private_ip
    string    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  data_list.[N].agent_id
    string    **参数解释**:
    主机上安装的杀毒Agent的唯一标识ID，用于关联主机与杀毒服务
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  data_list.[N].os_name
    string    **参数解释**:
    操作系统名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].host_status
    string    **参数解释**：
    主机状态
    **取值范围**:
    - ACTIVE：正在运行
    - SHUTOFF：关机
    - BUILDING：创建中
    - ERROR：故障
  data_list.[N].agent_status
    string    **参数解释**：
    Agent状态
    **取值范围**:
    - installed：已安装
    - not_installed：未安装
    - online：在线
    - offline：离线
    - install_failed：安装失败
    - installing：安装中
    - not_online：不在线的（除了在线以外的所有状态，仅作为查询条件）
  data_list.[N].asset_value
    string    **参数解释**：
    资产重要性。
    **取值范围**：
    - important ：重要资产。
    - common ：一般资产。
    - test ：测试资产。
  data_list.[N].os_type
    string    操作系统类型，包含如下2种。
      - Linux ：Linux
      - Windows ：Windows
  data_list.[N].group_id
    string    服务器组ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "8c33b73f6c5161c994530cb4c85bc518e193e9241f768028c29ae12b2f47f693",
      "group_id": "d93***06-5282-3017-9077-e385ea***1af",
      "host_id": "990***33-04e7-4803-aeeb-2e5b6b***7df",
      "host_name": "cce-test-l***",
      "os_type": "Linux",
      "private_ip": "192.168.0.***,192.168.0.***",
      "public_ip": "100.95.146.47"
    }
  ],
  "total_num": 36
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
