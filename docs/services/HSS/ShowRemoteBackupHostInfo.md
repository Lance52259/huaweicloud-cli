# ShowRemoteBackupHostInfo

查询远端备份服务器信息：查询远端备份服务器的相关信息，包含服务器名称、地址、端口号、备份路径、运行状态信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/wtp/{{host_id}}/backup-host`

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
```

## 请求示例

```bash
hcloud HSS ShowRemoteBackupHostInfo --cli-profile=profileName --project_id=value --host_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  backup_addr
    string    远端备份服务器的地址，包含IP和端口
  backup_host_id
    string    远端备份服务器的服务器ID
  backup_host_name
    string    远端备份服务器的服务器名称
  remote_backup
    boolean    **参数解释**
    服务器是否开启远端备份
    **取值范围**
    - true : 已开启远端备份。
    - false: 未开启远端备份。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_addr": "192.168.1.2:8080",
  "backup_host_id": "96ae7317-b5c4-4bc8-aa90-eda53f23e99e",
  "backup_host_name": "test",
  "remote_backup": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
