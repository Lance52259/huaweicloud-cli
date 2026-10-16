# ListBackupVaults

查询备份存储库列表，若进行绑定主机，则需要额外判断，同时满足以下条件：1、存储库状态为“可用”状态；2、备份策略状态为“已启用”；3、存储库有剩余可用备份容量；4、存储库绑定的服务器数量少于256。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/ransomware/optional/vaults`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --vault_id
    optional    string    query    备份存储库id
  --vault_name
    optional    string    query    备份存储库名称
```

## 请求示例

1. 执行 `hcloud HSS ListBackupVaults --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListBackupVaults --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "vault_id": "value",
    "vault_name": "value"
  }
}
```

```bash
hcloud HSS ListBackupVaults --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    查询备份存储库总数
  data_list.[N].vault_id
    string    存储库ID
  data_list.[N].vault_name
    string    存储库名称
  data_list.[N].vault_size
    integer    存储库总容量，单位GB
  data_list.[N].vault_used
    integer    已使用容量，单位MB，指的是已有备份占用的容量，例如绑定了1台主机，已经有两个备份数，两个备份60G，则已使用容量为60G。
  data_list.[N].vault_allocated
    integer    已分配容量，单位GB，指绑定的服务器大小，例如绑定了1台主机，主机大小40G，则已分配容量为40G。
  data_list.[N].vault_charging_mode
    string    存储库创建模式：
      - 按需：post_paid
      - 包周期：pre_paid
  data_list.[N].vault_status
    string    存储库状态。
      - available：可用。
      - lock：被锁定。
      - frozen：冻结。
      - deleting：删除中。
      - error：错误。
  data_list.[N].backup_policy_id
    string    备份策略ID，若为空，则为未绑定状态，若不为空，通过backup_policy_enabled字段判断策略是否启用
  data_list.[N].backup_policy_name
    string    备份策略名称
  data_list.[N].backup_policy_enabled
    boolean    备份策略是否启用
  data_list.[N].resources_num
    integer    已绑定服务器（个）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "backup_policy_enabled": true,
      "backup_policy_id": "77d-6963-4ea3XXX",
      "backup_policy_name": "policy_XXX",
      "resources_num": 1,
      "vault_allocated": 2097152,
      "vault_charging_mode": "pre_paid",
      "vault_id": "48a-5f59-4541XXX",
      "vault_name": "vault-XXX",
      "vault_size": 2097152,
      "vault_status": "available",
      "vault_used": 2097152
    }
  ],
  "total_num": 2097152
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
