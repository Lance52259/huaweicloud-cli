# ListPluginInstallScript

获取docker插件安装脚本。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/setting/docker-plugin-install-script`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --operate_type
    required    string    query    **参数解释**：
    操作类型
    **约束限制**：
    不涉及
    **取值范围**：
    - install：安装。
    - upgrade：升级。
    - uninstall：卸载。
    
    **默认取值**：
    install
  --plugin
    required    string    query    **参数解释**：
    插件类型
    **约束限制**：
    不涉及
    **取值范围**：
    - opa-docker-authz：docker插件。
    
    **默认取值**：
    opa-docker-authz
  --batch_install
    optional    boolean    query    **参数解释**：
    是否批量安装
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是。
    - false：否。
    
    **默认取值**：
    true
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
  --outside_host
    optional    boolean    query    **参数解释**：
    是否非华为云
    **约束限制**：
    不涉及
    **取值范围**：
    - true：是。
    - false：否。
    
    **默认取值**：
    false
```

## 请求示例

1. 执行 `hcloud HSS ListPluginInstallScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListPluginInstallScript --skeleton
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
    "operate_type": "value",
    "outside_host": true,
    "plugin": "value"
  }
}
```

```bash
hcloud HSS ListPluginInstallScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].package_type
    string    **参数解释**：
    安装包类型
    **取值范围**：
    字符长度0-128位
  data_list.[N].cmd
    string    **参数解释**：
    命令cmd
    **取值范围**：
    字符长度1-256位
  data_list.[N].package_download_url
    string    **参数解释**：
    包下载地址
    **取值范围**：
    字符长度1-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cmd": "xxx",
      "package_download_url": "xxxx",
      "package_type": "xxx"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
