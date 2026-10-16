# ShowBackupInfoByBackupId

查询指定备份信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/ransomware/backup/{{backup_id}}/detail`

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
  --backup_id
    required    string    path    **参数解释**:
    备份ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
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
```

## 请求示例

```bash
hcloud HSS ShowBackupInfoByBackupId --cli-profile=profileName --project_id=value --backup_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**
    备份ID
    **取值范围**
    字符长度0-65535位
  name
    string    **参数解释**
    备份名称
    **取值范围**
    字符长度0-65535位
  image_type
    string    **参数解释**
    备份类型
    **取值范围**
    字符长度0-65535位
  vault_id
    string    **参数解释**
    备份所在的存储库ID
    **取值范围**
    字符长度0-65535位
  created_at
    integer    **参数解释**
    创建时间
    **取值范围**
    取值0-9223372036854775807
  status
    string    **参数解释**
    备份状态
    **取值范围**
    字符长度0-65535位
  resource_size
    integer    **参数解释**
    资源大小
    **取值范围**
    取值0-2147483647
  resource_id
    string    **参数解释**
    资源ID 对应host主机ID
    **取值范围**
    字符长度0-65535位
  resource_type
    string    **参数解释**
    资源类型
    **取值范围**
    字符长度0-65535位
  resource_name
    string    **参数解释**
    资源名称 对应host主机名称
    **取值范围**
    字符长度0-65535位
  children.[N].id
    string    **参数解释**
    卷备份ID
    **取值范围**
    字符长度0-65535位
  children.[N].name
    string    **参数解释**
    磁盘备份名称
    **取值范围**
    字符长度0-65535位
  children.[N].image_type
    string    **参数解释**
    备份类型
    **取值范围**
    字符长度0-65535位
  children.[N].vault_id
    string    **参数解释**
    备份所在的存储库ID
    **取值范围**
    字符长度0-65535位
  children.[N].status
    string    **参数解释**
    备份状态
    **取值范围**
    字符长度0-65535位
  children.[N].resource_size
    integer    **参数解释**
    创建时间
    **取值范围**
    取值0-2147483647
  children.[N].resource_id
    string    **参数解释**
    资源ID 对应host主机ID
    **取值范围**
    字符长度0-65535位
  children.[N].resource_type
    string    **参数解释**
    资源类型
    **取值范围**
    字符长度0-65535位
  children.[N].resource_name
    string    **参数解释**
    资源名称 对应host主机名称
    **取值范围**
    字符长度0-65535位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "children": [
    {
      "id": "id_children",
      "name": "dev1"
    }
  ],
  "id": "id",
  "name": "name",
  "resource_id": "resource_id"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
