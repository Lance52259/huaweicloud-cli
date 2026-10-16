# ListAppWhitelistPolicyProcessExtend

查询进程白名单策略进程扩展列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/app/{{policy_id}}/process-extend`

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
  --host_id
    required    string    query    **参数解释**:
    服务器ID
    **约束限制**:
    不涉及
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
hcloud HSS ListAppWhitelistPolicyProcessExtend --cli-profile=profileName --project_id=value --policy_id=value --host_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].process_name
    string    **参数解释**：
    进程名称
    **取值范围**：
    字符长度1-128位
  data_list.[N].process_path
    string    **参数解释**：
    进程路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].process_hash
    string    进程hash
  data_list.[N].container_id
    string    **参数解释**:
    容器ID
    **取值范围**:
    字符长度1-128位
  data_list.[N].cmdline
    string    **参数解释**:
    进程命令行
    **取值范围**:
    不涉及
  data_list.[N].file_size
    integer    **参数解释**:
    文件大小
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值9223372036854775807
    **默认取值**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cmdline": "/sbin/agetty --noclear tty1 linux",
      "container_id": "608xxxxx51cd6xxxxx8f97xxxxxe0fe",
      "file_size": 1024,
      "process_hash": "054c4a608a454b51cd68b9448f97d6b30e0fe7b94a0c13997bc644b682b80568",
      "process_name": "agetty",
      "process_path": "/usr/sbin/agetty"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
