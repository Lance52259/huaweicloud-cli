# ModifyDecoyPortPolicy

编辑动态端口蜜罐策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/honeypot-port/policy/{{policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    **参数解释**：
    策略ID
    **约束限制**：
    必填
    **取值范围**：
    字符长度1-64位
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
  --host_id.[N]
    required    array<string>    body    主机列表
  --os_type
    required    string    body    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux：Linux
    - Windows：Windows
  --policy_name
    required    string    body    策略名称
  --ports_list.[N].port
    required    integer    body    端口
  --ports_list.[N].protocol
    required    string    body    协议类型：
    - "tcp"
    - "tcp6"
  --white_ip.[N]
    required    array<string>    body    ip列表
  --group_list.[N]
    optional    array<string>    body    分组列表
```

## 请求示例

1. 执行 `hcloud HSS ModifyDecoyPortPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ModifyDecoyPortPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "group_list": [
      {}
    ],
    "host_id": [
      {}
    ],
    "os_type": "value",
    "policy_name": "value",
    "ports_list": [
      {
        "port": 1,
        "protocol": "value"
      }
    ],
    "white_ip": [
      {}
    ]
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS ModifyDecoyPortPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
