# ListDecoyPortAvailableHost

查看支持配置动态端口蜜罐的主机列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/honeypot-port/support-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --os_type
    required    string    query    操作系统类型，包含如下2种。
      - Linux ：Linux。
      - Windows ：Windows。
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
  --limit
    optional    integer    query    每页显示个数
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置
  --policy_id
    optional    string    query    策略id
  --ports
    optional    string    query    要设置的端口号,以,分割
```

## 请求示例

1. 执行 `hcloud HSS ListDecoyPortAvailableHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListDecoyPortAvailableHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "policy_id": "value",
    "ports": "value"
  }
}
```

```bash
hcloud HSS ListDecoyPortAvailableHost --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].conflict_port.[N]
    array<integer>    冲突的端口
  data_list.[N].os_type
    string    操作系统类型，包含如下2种。
    - Linux ：Linux。
    - Windows ：Windows.
  data_list.[N].group_name
    string    分组名称
  data_list.[N].group_id
    string    分组id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "bdcb6303b37c61342792f186e38d580b4b073e0024864019eaf982f30c9384db",
      "conflict_port": [
        0
      ],
      "group_id": "string",
      "group_name": "string",
      "host_id": "71a15ecc-049f-4cca-bd28-5e90aca1817f",
      "host_name": "HostName",
      "os_type": "Linux",
      "private_ip": "192.168.1.1"
    }
  ],
  "total_num": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
