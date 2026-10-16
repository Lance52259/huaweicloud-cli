# ListVulHostVaults

查询处理对应的主机存储库的列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/backup/host-vaults`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup_info_id
    required    string    query    **参数解释**:
    本次漏洞处置对应的备份信息id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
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
```

## 请求示例

1. 执行 `hcloud HSS ListVulHostVaults --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulHostVaults --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_info_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListVulHostVaults --cli-profile=profileName --cli-jsonInput=request.json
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
    取值0-10000
  data_list.[N].host_id
    string    **参数解释**:
    主机id
    **取值范围**:
    字符长度1-128位
  data_list.[N].host_name
    string    **参数解释**:
    主机名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].public_ip
    string    **参数解释**:
    主机公网ip
    **取值范围**:
    字符长度1-128位
  data_list.[N].private_ip
    string    **参数解释**:
    主机私网ip
    **取值范围**:
    字符长度1-128位
  data_list.[N].asset_value
    string    **参数解释**:
    主机的资产重要性
    **取值范围**:
    - important：重要资产
    - common：一般资产
    - test：测试资产
  data_list.[N].default_backup_name_suffix
    string    **参数解释**:
    默认备份名称的后缀
    **取值范围**:
    字符长度0-32位
  data_list.[N].default_vault.vault_name
    string    **参数解释**:
    存储库名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].default_vault.vault_id
    string    **参数解释**:
    存储库id
    **取值范围**:
    字符长度1-128位
  data_list.[N].vaults.[N].vault_name
    string    **参数解释**:
    存储库名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].vaults.[N].vault_id
    string    **参数解释**:
    存储库id
    **取值范围**:
    字符长度1-128位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "asset_value": "common",
      "default_backup_name_suffix": "a09f",
      "default_vault": {
        "vault_id": "b4xxxxa1-xxxx-402d-xxxx-124xxxxxx1e0",
        "vault_name": "vault-4f87"
      },
      "host_id": "caxxxxad-xxxx-4d46-xxxx-686xxxxxx515",
      "host_name": "my-host",
      "private_ip": "192.168.9.9",
      "public_ip": "100.99.9.9",
      "vaults": [
        {
          "vault_id": "b4xxxxa1-xxxx-402d-xxxx-124xxxxxx1e0",
          "vault_name": "vault-4f87"
        }
      ]
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
