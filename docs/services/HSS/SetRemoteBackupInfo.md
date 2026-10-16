# SetRemoteBackupInfo

为已开启网页防篡改的服务器，开启或关闭远端备份功能，仅限Linux服务器。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/wtp/{{host_id}}/set-remote-backup`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    服务器id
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
  --remote_backup
    required    boolean    body    **参数解释**:
    是否开启远端备份
    **约束限制**:
    不涉及
    **取值范围**:
    - true ：开启远端备份，需要填写 backup_addr 和 backup_host_id。
    - false ：关闭远端备份，无需填写 backup_addr 和 backup_host_id。
    
    **默认取值**:
    false
  --backup_addr
    optional    string    body    **参数解释**:
    远端备份地址，需包含IP和端口，格式为IP:端口
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --backup_host_id
    optional    string    body    **参数解释**:
    远端备份服务器的服务器ID，填写的远端备份服务器ID必须是已运行中的备份服务器ID
    **约束限制**:
    需要使用 ListBackupHostsInfo 接口查询已运行中的远端备份服务器，在 ListBackupHostsInfo 接口的响应体中，backup_host_status 等于 1 的 backup_host_id 是已运行的远端备份服务器ID
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS SetRemoteBackupInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS SetRemoteBackupInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "backup_addr": "value",
    "backup_host_id": "value",
    "remote_backup": true
  },
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS SetRemoteBackupInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
