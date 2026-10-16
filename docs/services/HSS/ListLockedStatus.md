# ListLockedStatus

按需计费的防护配额转包年/包月过程中，会将防护配额锁定，已锁定的防护配额不支持转包年/包月，通过该接口可查询主机安全防护配额的锁定状态。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/resources/{{resource_id}}/locked-status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    **参数解释**:
    主机安全防护配额的资源ID
    **约束限制**:
    仅支持查询项目ID与企业项目ID下防护配额资源的锁定状态
    **取值范围**:
    字符长度1-64位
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
hcloud HSS ListLockedStatus --cli-profile=profileName --project_id=value --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  locked_status
    boolean    **参数解释**:
    主机安全防护配额资源的锁定状态。
    **取值范围**:
    - true：已锁定，不可将按需计费的防护配额转为包年/包月。
    - false：未锁定，可将按需计费的防护配额转为包年/包月。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "locked_status": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
