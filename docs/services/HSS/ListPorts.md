# ListPorts

查询单服务器的开放端口列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/ports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    query    **参数解释**:
    服务器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --category
    optional    string    query    **参数解释**:
    类别，默认为host
    **约束限制**:
    不涉及
    **取值范围**:
    - host：主机
    - container：容器
    **默认取值**:
    host
  --enterprise_project_id
    optional    string    query    **参数解释**:
    主机所属的企业项目ID。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目。
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    0
  --host_ip
    optional    string    query    **参数解释**:
    主机IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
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
  --port
    optional    integer    query    **参数解释**:
    端口号
    **约束限制**:
    不涉及
    **取值范围**:
    最小值1，最大值65535
    **默认取值**:
    不涉及
  --status
    optional    string    query    **参数解释**:
    端口状态
    **约束限制**:
    不涉及
    **取值范围**:
    - danger: 危险端口
    - unknown: 无已知危险的端口
    
    **默认取值**:
    不涉及
  --type
    optional    string    query    **参数解释**:
    端口类型：目前包括TCP，UDP两种
    **约束限制**:
    不涉及
    **取值范围**:
    - TCP: TCP类型的端口
    - UDP: UDP类型的端口
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListPorts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListPorts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "port": 1,
    "status": "value",
    "type": "value"
  }
}
```

```bash
hcloud HSS ListPorts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    开放端口总数
    **取值范围**:
    最小值0，最大值10000
  data_list.[N].host_id
    string    **参数解释**:
    主机ID
    **取值范围**:
    字符长度1-128位
  data_list.[N].laddr
    string    **参数解释**:
    监听ip
    **取值范围**:
    字符长度1-128位
  data_list.[N].status
    string    **参数解释**:
    端口状态
    **取值范围**:
    - normal: 正常
    - danger: 危险
    - unknown: 未知
  data_list.[N].port
    integer    **参数解释**:
    端口号
    **取值范围**:
    最小值0，最大值65535
  data_list.[N].type
    string    **参数解释**:
    端口类型：目前包括TCP，UDP两种
    **取值范围**:
    - TCP: TCP类型的端口
    - UDP: UDP类型的端口
  data_list.[N].pid
    integer    **参数解释**:
    进程ID
    **取值范围**:
    最小值1，最大值65535
  data_list.[N].path
    string    **参数解释**:
    进程可执行文件路径
    **取值范围**:
    字符长度1-256位
  data_list.[N].agent_id
    string    **参数解释**:
    Agent ID
    **取值范围**:
    字符长度1-64位
  data_list.[N].container_id
    string    **参数解释**:
    容器ID
    **取值范围**:
    字符长度0-128位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "eb5d03f02fffd85aaf5d0ba5c992d97713244f420e0b076dcf6ae0574c78aa4b",
      "container_id": "",
      "host_id": "dd91cd32-a238-4c0e-bc01-3b11653714ac",
      "laddr": "0.0.0.0",
      "path": "/usr/sbin/dhclient",
      "pid": 1507,
      "port": 68,
      "status": "unknown",
      "type": "UDP"
    },
    {
      "agent_id": "eb5d03f02fffd85aaf5d0ba5c992d97713244f420e0b076dcf6ae0574c78aa4b",
      "container_id": "",
      "host_id": "dd91cd32-a238-4c0e-bc01-3b11653714ac",
      "laddr": "127.0.0.1",
      "path": "/usr/sbin/chronyd",
      "pid": 493,
      "port": 323,
      "status": "unknown",
      "type": "UDP"
    }
  ],
  "total_num": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
