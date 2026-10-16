# ShowAppRaspSwitchStatus

查询应用防护开启状态：查询单台服务器的应用防护功能开启状态。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/rasp/{{host_id}}/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    host id
  --app_type
    optional    string    query    应用类型，包含如下1种。
      - java ：java类型应用防护。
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
hcloud HSS ShowAppRaspSwitchStatus --cli-profile=profileName --project_id=value --host_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**:
    应用防护状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下7种。
    - app_install_processing：防护开启中。
    - app_protected：防护成功。
    - app_install_failed：防护失败（安装失败）。
    - app_not_configure：未防护。
    - app_partially_protected：部分防护。
    - app_all_failed：防护失败。
    - app_uninstall_processing：卸载中。
    **默认取值**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "app_install_processing"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
