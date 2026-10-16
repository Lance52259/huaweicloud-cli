# ListAntiVirusPaidHosts

查询付费病毒查杀服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/antivirus/pay-per-scan/hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --start_type
    required    string    query    **参数解释**:
    启动类型
    **约束限制**:
    不涉及
    **取值范围**:
    - now ：立即启动
    - period : 周期启动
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
  --scan_type
    optional    string    query    任务类型，包含如下:
      - quick ：快速扫描
      - full : 全盘扫描
      - custom : 自定义扫描
```

## 请求示例

1. 执行 `hcloud HSS ListAntiVirusPaidHosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAntiVirusPaidHosts --skeleton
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
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "scan_type": "value",
    "start_type": "value"
  }
}
```

```bash
hcloud HSS ListAntiVirusPaidHosts --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].group_id
    string    **参数解释**:
    主机所属服务器组的唯一标识ID
    **取值范围**:
    字符长度0-64位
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
  data_list.[N].os_type
    string    **参数解释**:
    操作系统类型
    **取值范围**:
    包含如下2种
      - Linux：Linux
      - Windows：Windows
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "bdcb6303b37c6134*****024864019eaf982f30c9384db",
      "group_id": "7dc07****653-a4*6d-44f7-ac27-5471***98ace2",
      "host_id": "71a15***ecc-049f-4cca-bd28-5e90a***817f",
      "host_name": "HostName",
      "os_type": "Linux",
      "private_ip": "192.168.1.1",
      "public_ip": "127.0.0.1"
    }
  ],
  "total_num": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
