# BatchStartProtection

批量开启勒索病毒防护，若开启备份防护，请保证该region有cbr云备份服务。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/ransomware/protection/batch-open`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --backup_protection_status
    required    string    body    是否服务器备份，包含如下：
      - closed ：关闭。
      - opened ：开启。
      若选择开启服务器备份，则vault_id必填
  --host_id_list.[N]
    required    array<string>    body    开启防护的host id列表
  --operating_system
    required    string    body    操作系统，包含如下：
      - Windows : Windows系统
      - Linux : Linux系统
  --ransom_protection_status
    required    string    body    勒索防护是否开启，包含如下：
      - closed ：关闭。
      - opened ：开启。
      若选择开启，protection_policy_id必填一项
  --protection_policy_id
    optional    string    body    防护策略ID，若ransom_protection_status为opened，则该字段必选
  --vault_id
    optional    string    body    需要绑定的存储库ID，若backup_protection_status为opened，则该字段必填
```

## 请求示例

1. 执行 `hcloud HSS BatchStartProtection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS BatchStartProtection --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "backup_protection_status": "value",
    "host_id_list": [
      {}
    ],
    "operating_system": "value",
    "protection_policy_id": "value",
    "ransom_protection_status": "value",
    "vault_id": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS BatchStartProtection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
