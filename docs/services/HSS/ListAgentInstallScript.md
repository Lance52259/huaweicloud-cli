# ListAgentInstallScript

查询agent安装脚本。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/setting/agent-install-script`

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
  --os_arch
    required    string    query    系统架构：x86_64和aarch64；当os_type为Windows时，只能选择x86_64
  --os_type
    required    string    query    os类型：Windows和Linux
  --batch_install
    optional    boolean    query    是否批量安装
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
  --outside_group_id
    optional    string    query    服务器组ID，此参数已废弃
  --outside_host
    optional    boolean    query    是否非华为云
  --type
    optional    string    query    类型：password和ssh_key
```

## 请求示例

1. 执行 `hcloud HSS ListAgentInstallScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAgentInstallScript --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "batch_install": true,
    "enterprise_project_id": "value",
    "os_arch": "value",
    "os_type": "value",
    "outside_group_id": "value",
    "outside_host": true,
    "type": "value"
  }
}
```

```bash
hcloud HSS ListAgentInstallScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  install_script_list.[N].package_type
    string    包类型
  install_script_list.[N].cmd
    string    命令
  install_script_list.[N].package_download_url
    string    包下载url
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "install_script_list": [
    {
      "cmd": "curl -k -O xxxxxxagent_Install.sh",
      "package_type": "Linux"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
